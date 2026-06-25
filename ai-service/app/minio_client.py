import os
import logging
import tempfile
from typing import Optional, BinaryIO
from minio import Minio
from minio.error import S3Error
from app.config import settings

logger = logging.getLogger(__name__)


class MinioClientWrapper:
    _instance: Optional["MinioClientWrapper"] = None
    _client: Optional[Minio] = None

    def __new__(cls) -> "MinioClientWrapper":
        if cls._instance is None:
            cls._instance = super().__new__(cls)
        return cls._instance

    def connect(self) -> Minio:
        if self._client is None:
            try:
                self._client = Minio(
                    endpoint=settings.MINIO_ENDPOINT,
                    access_key=settings.MINIO_ACCESS_KEY,
                    secret_key=settings.MINIO_SECRET_KEY,
                    secure=False,
                )
                if not self._client.bucket_exists(settings.MINIO_BUCKET):
                    self._client.make_bucket(settings.MINIO_BUCKET)
                    logger.info(f"Created bucket {settings.MINIO_BUCKET}")
                logger.info(f"Connected to MinIO at {settings.MINIO_ENDPOINT}")
            except Exception as e:
                logger.error(f"Failed to connect to MinIO: {e}")
                raise
        return self._client

    @property
    def client(self) -> Minio:
        if self._client is None:
            return self.connect()
        return self._client

    def download_file(self, object_path: str) -> str:
        temp_dir = tempfile.gettempdir()
        local_path = os.path.join(temp_dir, os.path.basename(object_path))
        try:
            self.client.fget_object(settings.MINIO_BUCKET, object_path, local_path)
            logger.info(f"Downloaded {object_path} to {local_path}")
            return local_path
        except S3Error as e:
            logger.error(f"Failed to download {object_path}: {e}")
            raise

    def get_file_stream(self, object_path: str) -> BinaryIO:
        try:
            response = self.client.get_object(settings.MINIO_BUCKET, object_path)
            logger.info(f"Got stream for {object_path}")
            return response
        except S3Error as e:
            logger.error(f"Failed to get stream for {object_path}: {e}")
            raise

    def delete_file(self, object_path: str) -> None:
        try:
            self.client.remove_object(settings.MINIO_BUCKET, object_path)
            logger.info(f"Deleted {object_path} from MinIO")
        except S3Error as e:
            logger.error(f"Failed to delete {object_path}: {e}")
            raise


minio_client = MinioClientWrapper()
