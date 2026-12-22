"""Collect license evidence for the pinned M0.2 legacy validation scope."""

import argparse
from collections import defaultdict
from email import policy
from email.parser import BytesParser
from hashlib import sha256
from importlib import metadata
from io import BytesIO
import json
from pathlib import Path
import re
import subprocess
import sysconfig
import tomllib
from urllib.parse import unquote, urlsplit
from urllib.request import urlopen
from zipfile import ZipFile


REVISION = "8689bf262d59c743753af14175e40df5623dc258"
NOTICE_FILE = re.compile(
    r"^(licen[cs]es?|copying|copyright|notices?|unlicense|third[ _-]?party[ _-]?notices?)([._-]|$)", re.I
)


def checked(*args, cwd):
    return subprocess.check_output(args, cwd=cwd, encoding="utf-8")


def digest(path):
    return sha256(path.read_bytes()).hexdigest()


def evidence(root, paths):
    results = []
    for path in sorted(set(paths)):
        if path.is_file() and path.resolve().is_relative_to(root.resolve()):
            results.append({"path": path.relative_to(root).as_posix(), "sha256": digest(path)})
    return results


def json_stream(output):
    decoder = json.JSONDecoder()
    output = output.lstrip()
    while output:
        record, end = decoder.raw_decode(output)
        yield record
        output = output[end:].lstrip()


def canonical_name(name):
    return re.sub(r"[-_.]+", "-", name).lower()


def sbom_index(sbom):
    index = defaultdict(set)
    for component in sbom["components"]:
        purl = unquote(component.get("purl", "").split("?")[0].split("#")[0])
        if purl.startswith("pkg:pypi/"):
            name, _, version = purl.removeprefix("pkg:pypi/").partition("@")
            purl = f"pkg:pypi/{canonical_name(name)}@{version}"
        if not purl.startswith(("pkg:golang/", "pkg:pypi/")):
            continue
        licenses = index[purl]
        for entry in component.get("licenses", []):
            license_data = entry.get("license", {})
            label = entry.get("expression") or license_data.get("id") or license_data.get("name")
            if label:
                licenses.add(label)
    return index


def go_inventory(control, sbom):
    manifest = json.loads(checked("go", "mod", "edit", "-json", cwd=control))
    if manifest.get("Replace") or manifest.get("Exclude"):
        raise ValueError("Go module replacements or exclusions require a scope review")
    module = manifest["Module"]["Path"]
    required = {(row["Path"], row["Version"]): row for row in manifest["Require"]}
    sums = {(name, version): checksum for name, version, checksum in
            (line.split() for line in (control / "go.sum").read_text().splitlines())}
    archives = {(name, version) for name, version in sums if not version.endswith("/go.mod")}
    if not required or required.keys() - archives:
        raise ValueError("Go modules in go.mod are missing archive hashes in go.sum")
    modules = [f"{name}@{version}" for name, version in sorted(archives)]
    records = json_stream(checked("go", "mod", "download", "-json", *modules, cwd=control))
    records = {(row["Path"], row["Version"]): row for row in records}
    if records.keys() != archives:
        raise ValueError("Downloaded Go module set differs from the archive entries in go.sum")

    third_party = []
    for (name, version), record in sorted(records.items()):
        for suffix, field in (("", "Sum"), ("/go.mod", "GoModSum")):
            if sums.get((name, version + suffix)) != record[field]:
                raise ValueError(f"Missing or changed go.sum entry for {name}@{version}{suffix}")
        requirement = required.get((name, version))
        scope = "checksum-only"
        if requirement is not None:
            scope = "indirect" if requirement.get("Indirect") else "direct"
        root = Path(record["Dir"])
        purl = f"pkg:golang/{name}@{version}"
        files = evidence(root, (path for path in root.iterdir() if NOTICE_FILE.match(path.name)))
        third_party.append({
            "purl": purl,
            "scope": scope,
            "module_checksum": record["Sum"],
            "sbom_licenses": sorted(sbom.get(purl, ())),
            "root_license_files": files,
        })
    return [{"purl": f"pkg:golang/{module}", "revision": REVISION}], third_party


def is_license_file(path):
    return NOTICE_FILE.match(path.name) or "licenses" in path.parts


def python_license_headers(headers):
    license_text = headers.get("License", "").strip()
    return {
        "license_expression": headers.get("License-Expression", ""),
        "legacy_license": (license_text if len(license_text) <= 160 and "\n" not in license_text
                           else "See License header in METADATA"),
        "license_classifiers": [item.removeprefix("License :: ")
                                for item in headers.get_all("Classifier", [])
                                if item.startswith("License :: ")],
    }


def locked_wheel_evidence(package, key):
    # The remaining marker-excluded packages in this lock have one universal wheel each.
    wheels = [wheel for wheel in package.get("wheels", []) if wheel["url"].endswith("-none-any.whl")]
    if len(wheels) != 1:
        raise ValueError(f"No unambiguous universal wheel for lock-only Python package {key}")
    wheel = wheels[0]
    url = urlsplit(wheel["url"])
    if url.scheme != "https" or url.netloc != "files.pythonhosted.org":
        raise ValueError(f"Unexpected registry wheel host for {key}")
    with urlopen(wheel["url"], timeout=30) as response:
        data = response.read(wheel["size"] + 1)
    if len(data) != wheel["size"] or "sha256:" + sha256(data).hexdigest() != wheel["hash"]:
        raise ValueError(f"Lock hash or size mismatch for Python wheel {key}")
    with ZipFile(BytesIO(data)) as archive:
        [metadata_path] = [name for name in archive.namelist() if name.endswith(".dist-info/METADATA")]
        raw_metadata = archive.read(metadata_path)
        headers = BytesParser(policy=policy.default).parsebytes(raw_metadata)
        if (canonical_name(headers["Name"]), headers["Version"]) != key:
            raise ValueError(f"Wheel metadata differs from the Python lock key {key}")
        files = [
            {"path": entry.filename, "sha256": sha256(archive.read(entry)).hexdigest()}
            for entry in sorted(archive.infolist(), key=lambda entry: entry.filename)
            if not entry.is_dir() and is_license_file(Path(entry.filename))
        ]
    return {
        **python_license_headers(headers),
        "wheel_checksum": wheel["hash"],
        "license_files": files,
    }


def python_inventory(runtime, sbom):
    project = tomllib.loads((runtime / "pyproject.toml").read_text(encoding="utf-8"))["project"]
    lock = tomllib.loads((runtime / "uv.lock").read_text(encoding="utf-8"))
    first_party_key = (canonical_name(project["name"]), project["version"])
    installed = {}
    for dist in metadata.distributions(path=[sysconfig.get_path("purelib")]):
        key = (canonical_name(dist.metadata["Name"]), dist.version)
        if key in installed:
            raise ValueError(f"Duplicate installed Python distribution {key}")
        installed[key] = dist

    first_party, third_party = [], []
    for package in sorted(lock["package"], key=lambda package: (package["name"], package["version"])):
        key = (canonical_name(package["name"]), package["version"])
        purl = f"pkg:pypi/{key[0]}@{key[1]}"
        if package["source"] == {"editable": "."} and key == first_party_key:
            first_party.append({"purl": purl, "declared_license": project.get("license", {})})
            continue
        if set(package["source"]) != {"registry"}:
            raise ValueError(f"Unexpected Python lock source for {purl}")
        row = {"purl": purl, "sbom_licenses": sorted(sbom.get(purl, ()))}
        dist = installed.pop(key, None)
        row["scope"] = "installed" if dist else "lock-only"
        if dist:
            row.update(python_license_headers(dist.metadata))
            root = Path(dist.locate_file(""))
            files = (Path(dist.locate_file(path)) for path in (dist.files or []) if is_license_file(path))
            row["license_files"] = evidence(root, files)
        else:
            row.update(locked_wheel_evidence(package, key))
        third_party.append(row)
    if installed or len(first_party) != 1 or not any(row["scope"] == "installed" for row in third_party):
        raise ValueError(f"Python environment or first-party entry does not match uv.lock: {sorted(installed)}")
    return first_party, third_party


def compare(sbom, ecosystem, first_party, third_party):
    first_party_ids = {row["purl"] for row in first_party}
    inventory_ids = {row["purl"] for row in third_party}
    sbom_ids = {purl for purl in sbom if purl.startswith(f"pkg:{ecosystem}/")}
    sbom_first_party = {purl for purl in sbom_ids if purl in first_party_ids
                        or (ecosystem == "golang" and purl.partition("@")[0] in first_party_ids)}
    sbom_third_party = sbom_ids - sbom_first_party
    return {
        "third_party_count": len(inventory_ids),
        "matched_third_party_count": len(inventory_ids & sbom_third_party),
        "inventory_only": sorted(inventory_ids - sbom_third_party),
        "sbom_only": [{"purl": purl, "sbom_licenses": sorted(sbom[purl])}
                      for purl in sorted(sbom_third_party - inventory_ids)],
        "sbom_first_party": sorted(sbom_first_party),
        "missing_first_party": sorted(first_party_ids - sbom_first_party),
    }


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("legacy", type=Path)
    parser.add_argument("sbom", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    legacy = args.legacy.resolve()
    if checked("git", "rev-parse", "HEAD", cwd=legacy).strip() != REVISION:
        raise ValueError(f"Expected pinned legacy revision {REVISION}")
    subprocess.run(["git", "diff", "--quiet", "HEAD", "--"], cwd=legacy, check=True)
    sbom = sbom_index(json.loads(args.sbom.read_text(encoding="utf-8")))
    args.output.mkdir(parents=True, exist_ok=True)
    reconciliation = {"source_revision": REVISION, "source_sbom_sha256": digest(args.sbom)}
    scopes = (
        ("go", "golang", "apps/control", ("go.mod", "go.sum"), go_inventory),
        ("python", "pypi", "apps/runtime", ("pyproject.toml", "uv.lock"), python_inventory),
    )
    for language, ecosystem, folder, manifests, collector in scopes:
        first_party, third_party = collector(legacy / folder, sbom)
        report = {
            "source_revision": REVISION,
            "manifest_sha256": {f"{folder}/{name}": digest(legacy / folder / name) for name in manifests},
            "first_party": first_party,
            "third_party": third_party,
        }
        (args.output / f"{language}-licenses.json").write_text(json.dumps(report, indent=2) + "\n", encoding="utf-8")
        reconciliation[language] = compare(sbom, ecosystem, first_party, third_party)
    (args.output / "sbom-reconciliation.json").write_text(json.dumps(reconciliation, indent=2) + "\n", encoding="utf-8")
    for language in ("go", "python"):
        if reconciliation[language]["inventory_only"] or reconciliation[language]["missing_first_party"]:
            raise SystemExit(f"{language} inventory is missing components in the source SBOM. See reconciliation.")


if __name__ == "__main__":
    main()
