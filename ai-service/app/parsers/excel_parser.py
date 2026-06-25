import logging
import openpyxl
import pandas as pd

logger = logging.getLogger(__name__)


class ExcelParser:
    def parse(self, file_path: str) -> list[dict]:
        chunks = []
        try:
            wb = openpyxl.load_workbook(file_path, read_only=True, data_only=True)
            sheet_names = wb.sheetnames

            for sheet_name in sheet_names:
                df = pd.read_excel(file_path, sheet_name=sheet_name, engine="openpyxl")
                if df.empty:
                    continue

                text_lines = [f"--- Sheet: {sheet_name} ---"]
                text_lines.append(" | ".join(str(col) for col in df.columns))
                for _, row in df.iterrows():
                    text_lines.append(" | ".join(str(val) for val in row))

                chunk_text = "\n".join(text_lines)
                chunks.append({
                    "text": chunk_text,
                    "metadata": {
                        "source_type": "excel",
                        "sheet_name": sheet_name,
                        "num_rows": len(df),
                        "num_columns": len(df.columns),
                    },
                })

            wb.close()
            logger.info(f"Parsed Excel {file_path}: {len(chunks)} sheets")
            return chunks

        except Exception as e:
            logger.error(f"Failed to parse Excel {file_path}: {e}")
            raise
