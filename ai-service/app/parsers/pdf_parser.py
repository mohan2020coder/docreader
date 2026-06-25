import logging
from typing import Optional
import fitz

logger = logging.getLogger(__name__)


class PDFParser:
    def parse(self, file_path: str) -> list[dict]:
        chunks = []
        try:
            doc = fitz.open(file_path)
            metadata = doc.metadata or {}
            title = metadata.get("title", "")
            author = metadata.get("author", "")
            subject = metadata.get("subject", "")

            doc_meta = {
                "title": title,
                "author": author,
                "subject": subject,
                "source_type": "pdf",
            }

            for page_num in range(len(doc)):
                page = doc[page_num]
                page_text = page.get_text()

                blocks = page.get_text("blocks")
                headings = []
                for block in blocks:
                    if block[6] != 0:
                        continue
                    text = block[4].strip()
                    if not text:
                        continue
                    font_info = self._get_font_info(page, block)
                    if font_info and self._is_heading(font_info):
                        headings.append(text)

                if page_text.strip():
                    chunks.append({
                        "text": page_text.strip(),
                        "metadata": {
                            **doc_meta,
                            "page_number": page_num + 1,
                            "headings": headings,
                        },
                    })

            doc.close()
            logger.info(f"Parsed PDF {file_path}: {len(chunks)} page chunks")
            return chunks

        except Exception as e:
            logger.error(f"Failed to parse PDF {file_path}: {e}")
            raise

    def _get_font_info(self, page, block) -> Optional[dict]:
        try:
            text_dict = page.get_text("dict", clip=block[:4])
            for tblock in text_dict.get("blocks", []):
                for line in tblock.get("lines", []):
                    for span in line.get("spans", []):
                        return {
                            "size": span.get("size", 0),
                            "font": span.get("font", ""),
                            "flags": span.get("flags", 0),
                        }
        except Exception:
            pass
        return None

    def _is_heading(self, font_info: dict) -> bool:
        size = font_info.get("size", 0)
        flags = font_info.get("flags", 0)
        is_bold = bool(flags & 2**4)
        is_large = size > 12
        return is_bold or is_large
