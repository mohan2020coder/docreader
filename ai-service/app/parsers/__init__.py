import logging
from typing import Optional
from app.parsers.pdf_parser import PDFParser
from app.parsers.docx_parser import DOCXParser
from app.parsers.excel_parser import ExcelParser
from app.parsers.csv_parser import CSVParser
from app.parsers.text_parser import TextParser
from app.parsers.image_parser import ImageParser

logger = logging.getLogger(__name__)

PARSER_REGISTRY = {
    ".pdf": PDFParser,
    ".docx": DOCXParser,
    ".doc": DOCXParser,
    ".xlsx": ExcelParser,
    ".xls": ExcelParser,
    ".csv": CSVParser,
    ".txt": TextParser,
    ".text": TextParser,
    ".md": TextParser,
    ".rst": TextParser,
    ".png": ImageParser,
    ".jpg": ImageParser,
    ".jpeg": ImageParser,
    ".tiff": ImageParser,
    ".tif": ImageParser,
    ".bmp": ImageParser,
}


def get_parser(file_extension: str):
    ext = file_extension.lower()
    parser_class = PARSER_REGISTRY.get(ext)
    if parser_class is None:
        logger.warning(f"No parser found for extension {ext}, falling back to text parser")
        return TextParser()
    logger.info(f"Using parser {parser_class.__name__} for extension {ext}")
    return parser_class()
