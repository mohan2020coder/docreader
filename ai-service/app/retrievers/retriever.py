import logging
from typing import Optional, Any
from app.config import settings
from app.embeddings.embedder import embedder
from app.qdrant_client import qdrant
from app.models import DocumentChunk

logger = logging.getLogger(__name__)


class Retriever:
    async def retrieve(
        self,
        query: str,
        knowledge_base_id: str,
        top_k: Optional[int] = None,
        filters: Optional[dict[str, Any]] = None,
    ) -> tuple[list[DocumentChunk], list[float]]:
        k = top_k or settings.TOP_K

        query_vector = embedder.embed(query)

        search_filters = {}
        if filters:
            search_filters.update(filters)

        results = qdrant.search(
            knowledge_base_id=knowledge_base_id,
            vector=query_vector,
            top_k=k,
            filters=search_filters if search_filters else None,
        )

        chunks = []
        scores = []
        for point_id, score, payload in results:
            chunk = DocumentChunk(
                id=str(point_id),
                text=payload.get("text", ""),
                metadata=payload.get("metadata", {}),
            )
            chunks.append(chunk)
            scores.append(score)

        logger.info(f"Retrieved {len(chunks)} chunks for query (kb={knowledge_base_id})")
        return chunks, scores

    def build_context(self, chunks: list[DocumentChunk]) -> str:
        context_parts = []
        for i, chunk in enumerate(chunks):
            meta = chunk.metadata
            source = meta.get("source_file", meta.get("source_type", "unknown"))
            page = meta.get("page_number", "")
            heading = meta.get("heading", "")
            heading_str = f" [{heading}]" if heading else ""

            citation = f"[Source: {source}"
            if page:
                citation += f", Page {page}"
            citation += "]"

            context_parts.append(f"--- chunk {i + 1} {citation}{heading_str} ---\n{chunk.text}")

        return "\n\n".join(context_parts)

    async def hybrid_search(
        self,
        query: str,
        knowledge_base_id: str,
        top_k: Optional[int] = None,
        filters: Optional[dict[str, Any]] = None,
    ) -> tuple[list[DocumentChunk], list[float]]:
        return await self.retrieve(query, knowledge_base_id, top_k, filters)


retriever = Retriever()
