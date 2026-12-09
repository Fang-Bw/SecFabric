#!/usr/bin/env python3
"""Extract text, tables, and embedded OLE attachments from vendor API documents.

Supports .docx, .doc (via Windows Word COM or antiword fallback), .md, .txt, and .json/.yaml.
Especially useful for vendor Word docs whose JSON/XML response samples live inside
embedded OLE attachments (word/embeddings/oleObject*.bin).
"""

import argparse
import pathlib
import shutil
import subprocess
import sys
import zipfile


def parse_ole10native(data: bytes) -> tuple[str, bytes]:
    idx = 6
    end_label = data.index(b"\x00", idx)
    label = data[idx:end_label].decode("gbk", errors="replace")
    idx = end_label + 1
    end_src = data.index(b"\x00", idx)
    idx = end_src + 1
    idx += 4  # flags
    tmp_len = int.from_bytes(data[idx : idx + 4], "little")
    idx += 4 + tmp_len
    payload_len = int.from_bytes(data[idx : idx + 4], "little")
    idx += 4
    return label, data[idx : idx + payload_len]


def convert_doc_to_docx(src: pathlib.Path, dst_docx: pathlib.Path) -> pathlib.Path:
    try:
        import win32com.client as win32  # type: ignore

        word = win32.DispatchEx("Word.Application")
        word.Visible = False
        word.DisplayAlerts = 0
        try:
            doc = word.Documents.Open(str(src.resolve()), ReadOnly=True)
            doc.SaveAs2(str(dst_docx.resolve()), FileFormat=16)
            doc.Close(False)
            return dst_docx
        finally:
            word.Quit()
    except Exception as exc:
        soffice = shutil.which("soffice") or shutil.which("libreoffice")
        if soffice:
            subprocess.run(
                [soffice, "--headless", "--convert-to", "docx", "--outdir", str(dst_docx.parent), str(src)],
                check=True,
            )
            converted = dst_docx.parent / (src.stem + ".docx")
            if converted != dst_docx and converted.exists():
                converted.replace(dst_docx)
            return dst_docx
        raise RuntimeError(f"Failed to convert .doc to .docx (Word COM error: {exc}; soffice not found)") from exc


def extract_docx(docx_path: pathlib.Path, out_dir: pathlib.Path) -> None:
    from docx import Document  # type: ignore
    from docx.oxml.table import CT_Tbl  # type: ignore
    from docx.oxml.text.paragraph import CT_P  # type: ignore
    from docx.table import Table  # type: ignore
    from docx.text.paragraph import Paragraph  # type: ignore

    doc = Document(str(docx_path))
    lines: list[str] = []
    headings: list[tuple[int, int, str]] = []

    for child in doc.element.body.iterchildren():
        if isinstance(child, CT_P):
            p = Paragraph(child, doc)
            text = p.text.strip()
            if not text:
                continue
            style = p.style.name if p.style else ""
            if style.startswith("Heading"):
                lvl = min(int("".join(c for c in style if c.isdigit()) or "1"), 6)
                headings.append((len(lines) + 1, lvl, text))
                lines.append("#" * lvl + " " + text)
            else:
                lines.append(text)
        elif isinstance(child, CT_Tbl):
            tbl = Table(child, doc)
            rows = [[" ".join(c.text.split()) for c in r.cells] for r in tbl.rows]
            if not rows:
                continue
            ncols = max(len(r) for r in rows)
            for idx, r in enumerate(rows):
                padded = r + [""] * (ncols - len(r))
                lines.append("| " + " | ".join(c.replace("|", "\\|") for c in padded) + " |")
                if idx == 0:
                    lines.append("| " + " | ".join(["---"] * ncols) + " |")
            lines.append("")

    md_path = out_dir / "document.md"
    md_path.write_text("\n".join(lines) + "\n", encoding="utf-8")
    print(f"[ok] Extracted Markdown: {md_path} ({len(lines)} lines, {len(headings)} headings)")

    # Extract embedded OLE attachments if present
    emb_dir = out_dir / "embeddings"
    extracted = 0
    with zipfile.ZipFile(docx_path) as zf:
        ole_entries = sorted(
            [n for n in zf.namelist() if n.startswith("word/embeddings/") and not n.endswith("/")],
            key=lambda s: int("".join(c for c in s if c.isdigit()) or "0"),
        )
        if ole_entries:
            try:
                import olefile  # type: ignore
            except ImportError:
                print("[warn] Found embedded OLE objects but olefile is not installed; skipping embeddings")
                return
            emb_dir.mkdir(parents=True, exist_ok=True)
            for name in ole_entries:
                ole_id = pathlib.Path(name).stem
                raw = zf.read(name)
                try:
                    ole = olefile.OleFileIO(raw)
                    try:
                        if ole.exists("\x01Ole10Native"):
                            label, payload = parse_ole10native(ole.openstream("\x01Ole10Native").read())
                            target = emb_dir / f"{ole_id}_{pathlib.Path(label).name}"
                            target.write_bytes(payload)
                            extracted += 1
                            print(f"  [embed] {target.name} ({len(payload)} bytes)")
                    finally:
                        ole.close()
                except Exception as exc:
                    print(f"  [warn] {ole_id}: {exc}")
    if extracted:
        print(f"[ok] Extracted {extracted} embedded appendix file(s) to {emb_dir}")


def main() -> int:
    parser = argparse.ArgumentParser(description="Extract vendor API doc text, tables, and embedded OLE fixtures.")
    parser.add_argument("source", help="Path to vendor API document (.doc, .docx, .md, .txt)")
    parser.add_argument("-o", "--output", required=True, help="Output directory for extracted artifacts")
    args = parser.parse_args()

    src = pathlib.Path(args.source)
    if not src.is_file():
        print(f"[error] Source file not found: {src}", file=sys.stderr)
        return 1

    out_dir = pathlib.Path(args.output)
    out_dir.mkdir(parents=True, exist_ok=True)

    suffix = src.suffix.lower()
    if suffix == ".doc":
        docx_path = convert_doc_to_docx(src, out_dir / "converted.docx")
        extract_docx(docx_path, out_dir)
    elif suffix == ".docx":
        extract_docx(src, out_dir)
    else:
        dst = out_dir / src.name
        shutil.copy2(src, dst)
        print(f"[ok] Copied text/spec source to {dst}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
