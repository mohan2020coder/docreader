import logging
from PIL import Image, ImageEnhance, ImageFilter
import pytesseract

logger = logging.getLogger(__name__)


class ImageParser:
    def parse(self, file_path: str) -> list[dict]:
        chunks = []
        try:
            image = Image.open(file_path)
            original_format = image.format

            processed = self._preprocess(image)

            custom_config = r"--oem 3 --psm 6 -l eng"
            text = pytesseract.image_to_string(processed, config=custom_config)
            text = text.strip()

            if not text:
                logger.warning(f"No text extracted from image {file_path}")
                return chunks

            chunks.append({
                "text": text,
                "metadata": {
                    "source_type": "image",
                    "image_format": original_format,
                    "image_size": image.size,
                    "ocr_engine": "tesseract",
                },
            })

            logger.info(f"Parsed image {file_path}: extracted {len(text)} characters")
            return chunks

        except Exception as e:
            logger.error(f"Failed to parse image {file_path}: {e}")
            raise

    def _preprocess(self, image: Image.Image) -> Image.Image:
        img = image.convert("L")
        enhancer = ImageEnhance.Contrast(img)
        img = enhancer.enhance(2.0)
        img = img.filter(ImageFilter.SHARPEN)
        threshold = 128
        img = img.point(lambda x: 255 if x > threshold else 0, mode="1")
        img = img.convert("L")
        return img
