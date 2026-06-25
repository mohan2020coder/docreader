import logging
import pandas as pd
import chardet

logger = logging.getLogger(__name__)


class CSVParser:
    def parse(self, file_path: str) -> list[dict]:
        chunks = []
        try:
            with open(file_path, "rb") as f:
                raw = f.read(10000)
                result = chardet.detect(raw)
                encoding = result.get("encoding", "utf-8")

            df = pd.read_csv(file_path, encoding=encoding)
            if df.empty:
                logger.warning(f"CSV {file_path} is empty")
                return chunks

            text_lines = [" | ".join(str(col) for col in df.columns)]
            for _, row in df.iterrows():
                text_lines.append(" | ".join(str(val) for val in row))

            chunk_text = "\n".join(text_lines)
            chunks.append({
                "text": chunk_text,
                "metadata": {
                    "source_type": "csv",
                    "num_rows": len(df),
                    "num_columns": len(df.columns),
                    "encoding": encoding,
                },
            })

            logger.info(f"Parsed CSV {file_path}: {len(df)} rows")
            return chunks

        except Exception as e:
            logger.error(f"Failed to parse CSV {file_path}: {e}")
            raise
