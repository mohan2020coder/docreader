import logging
from docx import Document
from docx.opc.constants import RELATIONSHIP_TYPE as RT

logger = logging.getLogger(__name__)

HEADING_STYLES = {"Heading 1", "Heading 2", "Heading 3", "Heading 4", "Heading 5", "Heading 6"}


class DOCXParser:
    def parse(self, file_path: str) -> list[dict]:
        chunks = []
        try:
            doc = Document(file_path)

            metadata = {}
            try:
                core_props = doc.core_properties
                metadata["title"] = core_props.title or ""
                metadata["author"] = core_props.author or ""
                metadata["subject"] = core_props.subject or ""
                metadata["created"] = str(core_props.created) if core_props.created else ""
                metadata["modified"] = str(core_props.modified) if core_props.modified else ""
            except Exception:
                pass
            metadata["source_type"] = "docx"

            current_heading = ""
            paragraphs_text = []
            tables_text = []

            for para in doc.paragraphs:
                text = para.text.strip()
                if not text:
                    continue
                style_name = para.style.name if para.style else ""
                if style_name in HEADING_STYLES:
                    if paragraphs_text:
                        chunks.append({
                            "text": "\n".join(paragraphs_text),
                            "metadata": {**metadata, "heading": current_heading},
                        })
                        paragraphs_text = []
                    current_heading = text
                else:
                    paragraphs_text.append(text)

            if paragraphs_text:
                chunks.append({
                    "text": "\n".join(paragraphs_text),
                    "metadata": {**metadata, "heading": current_heading},
                })

            for idx, table in enumerate(doc.tables):
                table_rows = []
                for row in table.rows:
                    cells = [cell.text.strip() for cell in row.cells]
                    table_rows.append(" | ".join(cells))
                if table_rows:
                    table_text = "\n".join(table_rows)
                    chunks.append({
                        "text": f"[Table {idx + 1}]\n{table_text}",
                        "metadata": {**metadata, "heading": current_heading, "table_index": idx},
                    })

            logger.info(f"Parsed DOCX {file_path}: {len(chunks)} chunks")
            return chunks

        except Exception as e:
            logger.error(f"Failed to parse DOCX {file_path}: {e}")
            raise
