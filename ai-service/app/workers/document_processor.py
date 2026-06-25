import os
import logging
import uuid
import tempfile
from typing import Optional
from langchain.text_splitter import RecursiveCharacterTextSplitter
from sqlalchemy import text
from app.config import settings
from app.database import engine
from app.minio_client import minio_client
from app.qdrant_client import qdrant
from app.embeddings.embedder import embedder
from app.parsers import get_parser

logger = logging.getLogger(__name__)


class DocumentProcessor:
    async def process_document(
        self,
        document_id: str,
        knowledge_base_id: str,
        file_path: str,
        org_id: str,
        project_id: str,
        user_id: str,
    ) -> dict:
        local_path = None
        try:
            logger.info(f"Processing document {document_id} (kb={knowledge_base_id})")

            local_path = minio_client.download_file(file_path)

            file_extension = os.path.splitext(file_path)[1].lower()
            parser = get_parser(file_extension)
            parsed_chunks = parser.parse(local_path)

            if not parsed_chunks:
                logger.warning(f"No content extracted from {file_path}")
                return {"status": "completed", "chunks": 0, "document_id": document_id}

            text_splitter = RecursiveCharacterTextSplitter(
                chunk_size=settings.CHUNK_SIZE,
                chunk_overlap=settings.CHUNK_OVERLAP,
                separators=["\n\n", "\n", ". ", " ", ""],
            )

            all_chunks = []
            for parsed in parsed_chunks:
                chunk_text = parsed["text"]
                meta = parsed["metadata"]

                if len(chunk_text) > settings.CHUNK_SIZE:
                    sub_chunks = text_splitter.split_text(chunk_text)
                    for i, sub_text in enumerate(sub_chunks):
                        all_chunks.append({
                            "text": sub_text,
                            "metadata": {
                                **meta,
                                "org_id": org_id,
                                "project_id": project_id,
                                "doc_id": document_id,
                                "chunk_id": str(uuid.uuid4()),
                                "source_file": os.path.basename(file_path),
                                "sub_chunk_index": i,
                            },
                        })
                else:
                    all_chunks.append({
                        "text": chunk_text,
                        "metadata": {
                            **meta,
                            "org_id": org_id,
                            "project_id": project_id,
                            "doc_id": document_id,
                            "chunk_id": str(uuid.uuid4()),
                            "source_file": os.path.basename(file_path),
                            "sub_chunk_index": 0,
                        },
                    })

            if not all_chunks:
                logger.warning(f"No chunks generated for {file_path}")
                return {"status": "completed", "chunks": 0, "document_id": document_id}

            texts = [c["text"] for c in all_chunks]
            embeddings = embedder.embed_batch(texts)

            points = []
            for i, chunk in enumerate(all_chunks):
                point_id = str(uuid.uuid4())
                points.append((
                    point_id,
                    embeddings[i],
                    {
                        "text": chunk["text"],
                        "metadata": chunk["metadata"],
                    },
                ))

            qdrant.upsert_vectors(
                knowledge_base_id=knowledge_base_id,
                points=points,
            )

            logger.info(f"Processed document {document_id}: {len(all_chunks)} chunks, {len(points)} vectors")

            try:
                with engine.begin() as conn:
                    conn.execute(
                        text("""
                            UPDATE docreader.documents
                            SET status = 'indexed', page_count = :page_count, chunk_count = :chunk_count, updated_at = NOW()
                            WHERE id = :doc_id
                        """),
                        {"page_count": len(parsed_chunks), "chunk_count": len(all_chunks), "doc_id": document_id},
                    )
                    if knowledge_base_id:
                        conn.execute(
                            text("""
                                UPDATE docreader.knowledge_bases
                                SET document_count = (
                                    SELECT COUNT(*) FROM docreader.documents
                                    WHERE knowledge_base_id = :kb_id AND deleted_at IS NULL
                                ),
                                vector_count = vector_count + :vec_count,
                                updated_at = NOW()
                                WHERE id = :kb_id2
                            """),
                            {"kb_id": knowledge_base_id, "vec_count": len(points), "kb_id2": knowledge_base_id},
                        )
            except Exception as db_err:
                logger.warning(f"Failed to update document status in DB: {db_err}")

            return {
                "status": "completed",
                "chunks": len(all_chunks),
                "vectors": len(points),
                "document_id": document_id,
                "knowledge_base_id": knowledge_base_id,
            }

        except Exception as e:
            logger.error(f"Failed to process document {document_id}: {e}")
            raise

        finally:
            if local_path and os.path.exists(local_path):
                try:
                    os.remove(local_path)
                    logger.debug(f"Cleaned up temp file {local_path}")
                except Exception as e:
                    logger.warning(f"Failed to clean up temp file {local_path}: {e}")


document_processor = DocumentProcessor()
