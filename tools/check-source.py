"""Review the Git index without printing any matching private values."""
import hashlib
import re
import subprocess
from pathlib import Path
from urllib.parse import unquote

root = Path(__file__).resolve().parents[1]


def git(*args):
    return subprocess.check_output(["git", *args], cwd=root)


paths = {}
for entry in git("ls-files", "--stage", "-z").decode().split("\0"):
    if entry:
        info, name = entry.split("\t", 1)
        mode, digest, stage = info.split()
        if mode not in {"100644", "100755"} or stage != "0":
            raise SystemExit("Unexpected index entry: " + name)
        paths[name] = digest
if "README.md" not in paths:
    raise SystemExit("Stage the public source tree first.")
private = re.compile(
    r"(?i)-----BEGIN [\w ]*PRIVATE KEY|(?:PrivateKey|PresharedKey)\s*=\s*[A-Za-z0-9+/]{40}"
    r"|[a-z]:[\\/](?:Users|Nextcloud)[\\/]|(?:ghp_|github_pat_)[a-zA-Z0-9_]{20,}"
)
allowed = {".md", ".go", ".sum", ".mod", ".lua", ".ps1", ".py", ".java", ".xml", ".yml", ".json"}
# Each screenshot must be inspected for private details before its digest is added.
screens = {
    "docs/images/footer.png": "df10338851b5a14934dd170f130555296c26fa8b50fd24359cdf13d66fae78e0",
    "docs/images/connected.png": "36f0105f52b98419b9eac2b408138c0a2c2ea1f4c20a8e83dedccd7c3cfec022",
    "docs/images/disconnected.png": "0fe8d6c89bfbd88711058dd64481969667324b2b44573fb8aa1a7bcededad1bc",
    "docs/images/editor.png": "fea26ecabb8b356ca3286f12ae47ad8f1f43dcc7dc00c2cfc39d344ef9fe7b5c",
    "docs/images/confirm.png": "20fc0da7d4dd0ad77b38001988f19e5c701924c6f798f1ffa3fcb1616188d4ce"
}
for name in sorted(paths):
    path = root / name
    if name in screens:
        if hashlib.sha256(git("cat-file", "blob", paths[name])).hexdigest() != screens[name]:
            raise SystemExit("Unreviewed screenshot: " + name)
        continue
    if name not in {".gitignore", ".gitattributes", "LICENSE"} and path.suffix not in allowed:
        if path.parent != root / "notices" or path.suffix != ".txt":
            raise SystemExit("Unexpected staged file: " + name)
    data = git("cat-file", "blob", paths[name]).decode("utf-8-sig")
    if private.search(data) or "\0" in data or path.is_symlink():
        raise SystemExit("Review file privately: " + name)
    if path.suffix == ".md":
        if re.search(r"\b20\d\d-\d\d-\d\d\b", data):
            raise SystemExit("Remove journal dates from " + name)
        for link in re.findall(r"\]\(([^)]+)\)", data):
            if link.startswith(("https://", "#")):
                continue
            target = (path.parent / unquote(link.split("#")[0])).resolve()
            if target.relative_to(root).as_posix() not in paths:
                raise SystemExit("Broken local link in " + name)
print(len(paths), "staged files checked, including local documentation links")
