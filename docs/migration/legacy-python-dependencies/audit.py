"""Audit every registry version in the candidate uv.lock against PyPI."""

import json
import subprocess
import sys
import tomllib
from collections import defaultdict
from pathlib import Path
from tempfile import TemporaryDirectory


def main(destination: Path) -> int:
    lock = tomllib.loads(Path(__file__).with_name("uv.lock").read_text(encoding="utf-8"))
    locked_versions: dict[str, set[str]] = defaultdict(set)
    for package in lock["package"]:
        if package["source"] == {"editable": "."}:
            continue
        if package["source"] != {"registry": "https://pypi.org/simple"}:
            raise SystemExit(f"Unsupported locked source for {package['name']}: {package['source']}")
        locked_versions[package["name"]].add(package["version"])
    expected = {(name, version) for name, versions in locked_versions.items() for version in versions}

    dependencies = []
    with TemporaryDirectory() as temp:
        requirements = Path(temp) / "requirements.txt"
        output = Path(temp) / "report.json"
        # pip-audit accepts only one version per package name in each invocation.
        for index in range(max(map(len, locked_versions.values()))):
            pins = [
                f"{name}=={sorted(versions)[index]}\n"
                for name, versions in sorted(locked_versions.items())
                if index < len(versions)
            ]
            requirements.write_text("".join(pins), encoding="utf-8")
            output.unlink(missing_ok=True)
            result = subprocess.run(
                [
                    "uvx",
                    "--python",
                    "3.14.6",
                    "--from",
                    "pip-audit==2.10.1",
                    "pip-audit",
                    "--requirement",
                    str(requirements),
                    "--no-deps",
                    "--disable-pip",
                    "--strict",
                    "--vulnerability-service",
                    "pypi",
                    "--format",
                    "json",
                    "--desc",
                    "off",
                    "--progress-spinner",
                    "off",
                    "--output",
                    str(output),
                ]
            )
            if result.returncode not in (0, 1) or not output.is_file():
                raise SystemExit("pip-audit did not produce a complete report")
            dependencies.extend(json.loads(output.read_text(encoding="utf-8"))["dependencies"])

    skipped = [dep["name"] for dep in dependencies if "skip_reason" in dep]
    if skipped:
        raise SystemExit(f"pip-audit skipped locked packages: {', '.join(skipped)}")
    scanned = {(dep["name"], dep["version"]) for dep in dependencies}
    if scanned != expected or len(dependencies) != len(expected):
        raise SystemExit(f"Audit coverage mismatch: missing {expected - scanned}, extra {scanned - expected}")

    dependencies.sort(key=lambda dep: (dep["name"], dep["version"]))
    report = {"dependencies": dependencies, "fixes": []}
    destination.write_text(json.dumps(report, indent=2) + "\n", encoding="utf-8", newline="\n")
    findings = sum(len(dep["vulns"]) for dep in dependencies)
    print(f"Audited {len(scanned)} locked versions with {findings} advisory records and no skips")
    return int(findings > 0)


if __name__ == "__main__":
    if len(sys.argv) != 2:
        raise SystemExit("Usage: python audit.py <report.json>")
    raise SystemExit(main(Path(sys.argv[1])))
