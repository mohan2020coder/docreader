import logging
import chardet

logger = logging.getLogger(__name__)


class TextParser:
    def parse(self, file_path: str) -> list[dict]:
        chunks = []
        try:
            with open(file_path, "rb") as f:
                raw = f.read()
                result = chardet.detect(raw)
                encoding = result.get("encoding", "utf-8")

            text = raw.decode(encoding, errors="replace")
            text = text.strip()
            if not text:
                logger.warning(f"Text file {file_path} is empty")
                return chunks

            sections = text.split("\n\n")
            for idx, section in enumerate(sections):
                section = section.strip()
                if not section:
                    continue
                lines = section.split("\n")
                first_line = lines[0] if lines else ""
                is_heading = first_line.isupper() or len(first_line) < 100

                chunks.append({
                    "text": section,
                    "metadata": {
                        "source_type": "text",
                        "section_index": idx,
                        "heading": first_line if is_heading else "",
                        "encoding": encoding,
                    },
                })

            logger.info(f"Parsed text file {file_path}: {len(chunks)} sections")
            return chunks

        except Exception as e:
            logger.error(f"Failed to parse text file {file_path}: {e}")
            raise
