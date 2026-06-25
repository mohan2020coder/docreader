import logging
from typing import Optional, Any
from qdrant_client import QdrantClient as QdrantGrpcClient
from qdrant_client.http import models as qdrant_models
from app.config import settings

logger = logging.getLogger(__name__)


class QdrantClientWrapper:
    _instance: Optional["QdrantClientWrapper"] = None
    _client: Optional[QdrantGrpcClient] = None

    def __new__(cls) -> "QdrantClientWrapper":
        if cls._instance is None:
            cls._instance = super().__new__(cls)
        return cls._instance

    def connect(self) -> QdrantGrpcClient:
        if self._client is None:
            try:
                self._client = QdrantGrpcClient(
                    host=settings.QDRANT_HOST,
                    port=settings.QDRANT_PORT,
                    api_key=settings.QDRANT_API_KEY,
                    prefer_grpc=False,
                )
                self._client.get_collections()
                logger.info(f"Connected to Qdrant at {settings.QDRANT_HOST}:{settings.QDRANT_PORT}")
            except Exception as e:
                logger.error(f"Failed to connect to Qdrant: {e}")
                raise
        return self._client

    @property
    def client(self) -> QdrantGrpcClient:
        if self._client is None:
            return self.connect()
        return self._client

    def _collection_name(self, knowledge_base_id: str) -> str:
        return f"kb_{knowledge_base_id}"

    def _vector_size(self) -> int:
        if settings.EMBEDDING_MODEL == "all-MiniLM-L6-v2":
            return 384
        return 1536

    def collection_exists(self, knowledge_base_id: str) -> bool:
        name = self._collection_name(knowledge_base_id)
        collections = self.client.get_collections().collections
        return any(c.name == name for c in collections)

    def create_collection(self, knowledge_base_id: str) -> None:
        name = self._collection_name(knowledge_base_id)
        if self.collection_exists(knowledge_base_id):
            logger.info(f"Collection {name} already exists")
            return
        vector_size = self._vector_size()
        self.client.create_collection(
            collection_name=name,
            vectors_config=qdrant_models.VectorParams(
                size=vector_size,
                distance=qdrant_models.Distance.COSINE,
            ),
        )
        self.client.create_payload_index(
            collection_name=name,
            field_name="metadata.org_id",
            field_type=qdrant_models.PayloadSchemaType.KEYWORD,
        )
        self.client.create_payload_index(
            collection_name=name,
            field_name="metadata.project_id",
            field_type=qdrant_models.PayloadSchemaType.KEYWORD,
        )
        self.client.create_payload_index(
            collection_name=name,
            field_name="metadata.doc_id",
            field_type=qdrant_models.PayloadSchemaType.KEYWORD,
        )
        logger.info(f"Created collection {name} with {vector_size}d vectors")

    def delete_collection(self, knowledge_base_id: str) -> None:
        name = self._collection_name(knowledge_base_id)
        if not self.collection_exists(knowledge_base_id):
            return
        self.client.delete_collection(collection_name=name)
        logger.info(f"Deleted collection {name}")

    def upsert_vectors(
        self,
        knowledge_base_id: str,
        points: list[tuple[str, list[float], dict[str, Any]]],
        batch_size: int = 100,
    ) -> None:
        name = self._collection_name(knowledge_base_id)
        if not self.collection_exists(knowledge_base_id):
            self.create_collection(knowledge_base_id)

        for i in range(0, len(points), batch_size):
            batch = points[i : i + batch_size]
            qdrant_points = [
                qdrant_models.PointStruct(
                    id=point_id,
                    vector=vector,
                    payload=payload,
                )
                for point_id, vector, payload in batch
            ]
            self.client.upsert(
                collection_name=name,
                points=qdrant_points,
            )
        logger.info(f"Upserted {len(points)} vectors to {name}")

    def search(
        self,
        knowledge_base_id: str,
        vector: list[float],
        top_k: int = 5,
        filters: Optional[dict[str, Any]] = None,
    ) -> list[tuple[Any, float, dict[str, Any]]]:
        name = self._collection_name(knowledge_base_id)
        if not self.collection_exists(knowledge_base_id):
            logger.warning(f"Collection {name} does not exist")
            return []

        qdrant_filter = None
        if filters:
            must_conditions = []
            for key, value in filters.items():
                condition = qdrant_models.FieldCondition(
                    key=f"metadata.{key}",
                    match=qdrant_models.MatchValue(value=value),
                )
                must_conditions.append(condition)
            if must_conditions:
                qdrant_filter = qdrant_models.Filter(must=must_conditions)

        search_result = self.client.search(
            collection_name=name,
            query_vector=vector,
            limit=top_k,
            query_filter=qdrant_filter,
            with_payload=True,
        )

        results = []
        for point in search_result:
            results.append((point.id, point.score, point.payload or {}))
        return results

    def delete_vectors(self, knowledge_base_id: str, doc_id: str) -> None:
        name = self._collection_name(knowledge_base_id)
        if not self.collection_exists(knowledge_base_id):
            return
        self.client.delete(
            collection_name=name,
            points_selector=qdrant_models.FilterSelector(
                filter=qdrant_models.Filter(
                    must=[
                        qdrant_models.FieldCondition(
                            key="metadata.doc_id",
                            match=qdrant_models.MatchValue(value=doc_id),
                        )
                    ]
                )
            ),
        )
        logger.info(f"Deleted vectors for doc_id {doc_id} from {name}")

    def get_collection_stats(self, knowledge_base_id: str) -> Optional[dict[str, Any]]:
        name = self._collection_name(knowledge_base_id)
        if not self.collection_exists(knowledge_base_id):
            return None
        info = self.client.get_collection(collection_name=name)
        return {
            "name": name,
            "vectors_count": info.vectors_count,
            "segments_count": info.segments_count,
            "status": info.status,
        }


qdrant = QdrantClientWrapper()
