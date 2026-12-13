"""Package both local desktop builds without publishing or copying workspace data."""

from hashlib import sha256
from pathlib import Path
from subprocess import check_output
from tarfile import open as open_tar
from zipfile import ZIP_DEFLATED, ZipFile

root = Path(__file__).resolve().parents[1]
out = root / "bin" / "release"
guide = root / "docs" / "start-ru.txt"


def binary(platform, name):
    path = root / "bin" / name
    metadata = check_output(["go", "version", "-m", path], text=True)
    for setting in ("GOOS=" + platform, "GOARCH=amd64", "-tags=desktop,production"):
        if setting not in metadata:
            raise SystemExit(f"{path} missing {setting}")
    return path


def portable(info):
    info.uid = info.gid = info.mtime = 0
    info.uname = info.gname = ""
    info.mode = 0o755 if info.name == "quiz-nexus" else 0o644
    return info


def main():
    linux = binary("linux", "quiz-nexus")
    windows = binary("windows", "QuizNexus.exe")
    out.mkdir(parents=True, exist_ok=True)
    tar = out / "QuizNexus-linux-x64.tar.gz"
    zip_path = out / "QuizNexus-windows-x64.zip"
    with open_tar(tar, "w:gz") as archive:
        for file in (linux, guide):
            archive.add(file, arcname=file.name, filter=portable, recursive=False)
    with ZipFile(zip_path, "w", compression=ZIP_DEFLATED) as archive:
        for file in (windows, guide):
            archive.write(file, arcname=file.name)
    with (out / "SHA256SUMS").open("w", encoding="ascii", newline="\n") as sums:
        for file in (tar, zip_path):
            print(sha256(file.read_bytes()).hexdigest(), file.name, sep="  ", file=sums)


if __name__ == "__main__":
    main()
