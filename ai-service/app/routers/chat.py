import asyncio
import json
import logging
import re
from typing import AsyncGenerator, AsyncIterator
from fastapi import APIRouter, HTTPException
from fastapi.responses import StreamingResponse
from app.models import ChatRequest, ChatResponse, SearchQuery, SearchResult, DocumentChunk
from app.retrievers.retriever import retriever
from app.models.llm import get_llm
from app.config import settings

logger = logging.getLogger(__name__)
router = APIRouter(prefix="/api/v1", tags=["Chat"])


async def _stream_with_heartbeat(stream: AsyncIterator[str], heartbeat_interval: int = 10) -> AsyncIterator[str]:
    """Wrap an async stream with keepalive events to prevent idle timeouts."""
    iterator = stream.__aiter__()
    while True:
        try:
            chunk = await asyncio.wait_for(iterator.__anext__(), timeout=heartbeat_interval)
            yield chunk
        except asyncio.TimeoutError:
            yield ""
        except StopAsyncIteration:
            break


@router.post("/chat", response_model=ChatResponse)
async def chat(request: ChatRequest):
    try:
        llm = get_llm()

        chat_history = None
        question = request.message

        if request.conversation_id:
            chat_history = []
            condensed = await llm.condense_question(question, chat_history)
            if condensed:
                question = condensed

        context = ""
        citations = []

        if request.knowledge_base_id:
            try:
                chunks, scores = await retriever.retrieve(
                    query=question,
                    knowledge_base_id=request.knowledge_base_id,
                )
                if chunks:
                    context = retriever.build_context(chunks)
                    seen_sources = set()
                    for i, chunk in enumerate(chunks):
                        meta = chunk.metadata
                        doc_id = meta.get("document_id", "")
                        source = meta.get("source_file", meta.get("source_type", "unknown"))
                        page = meta.get("page_number", "")
                        score = float(scores[i]) if i < len(scores) else 0.0
                        excerpt = chunk.text[:200] if chunk.text else ""
                        key = f"{doc_id}:{page}"
                        if key not in seen_sources:
                            seen_sources.add(key)
                            citation = {
                                "id": doc_id or str(i),
                                "document_id": doc_id,
                                "document_name": source,
                                "source": source,
                                "page_number": page,
                                "excerpt": excerpt,
                                "score": score,
                            }
                            if page:
                                citation["page"] = page
                            citations.append(citation)
            except Exception as e:
                logger.warning(f"Retrieval failed (no KB or error): {e}")

        answer = await llm.generate(
            question=question,
            context=context,
            history=chat_history,
        )

        suggested = await llm.generate_follow_up(question, answer)

        return ChatResponse(
            answer=answer,
            citations=citations[:10],
            suggested_questions=suggested,
        )

    except Exception as e:
        logger.error(f"Chat error: {e}")
        raise HTTPException(status_code=500, detail=str(e))


@router.post("/chat/stream")
async def chat_stream(request: ChatRequest):
    try:
        llm = get_llm()

        question = request.message
        chat_history = None

        if request.conversation_id:
            chat_history = []
            condensed = await llm.condense_question(question, chat_history)
            if condensed:
                question = condensed

        context = ""
        citations = []

        if request.knowledge_base_id:
            try:
                chunks, scores = await retriever.retrieve(
                    query=question,
                    knowledge_base_id=request.knowledge_base_id,
                )
                if chunks:
                    context = retriever.build_context(chunks)
                    seen_sources = set()
                    for i, chunk in enumerate(chunks):
                        meta = chunk.metadata
                        doc_id = meta.get("document_id", "")
                        source = meta.get("source_file", meta.get("source_type", "unknown"))
                        page = meta.get("page_number", "")
                        score = float(scores[i]) if i < len(scores) else 0.0
                        excerpt = chunk.text[:200] if chunk.text else ""
                        key = f"{doc_id}:{page}"
                        if key not in seen_sources:
                            seen_sources.add(key)
                            citation = {
                                "id": doc_id or str(i),
                                "document_id": doc_id,
                                "document_name": source,
                                "source": source,
                                "page_number": page,
                                "excerpt": excerpt,
                                "score": score,
                            }
                            if page:
                                citation["page"] = page
                            citations.append(citation)
            except Exception as e:
                logger.warning(f"Retrieval failed (no KB or error): {e}")


        async def generate():
            citations_data = json.dumps({"type": "citations", "citations": citations[:10]})
            yield f"data: {citations_data}\n\n"

            full_answer = ""
            stream = llm.generate_stream(question=question, context=context, history=chat_history)
            async for chunk in _stream_with_heartbeat(stream, heartbeat_interval=10):
                if chunk:
                    full_answer += chunk
                    data = json.dumps({"type": "answer", "content": chunk})
                    yield f"data: {data}\n\n"
                else:
                    yield ": keepalive\n\n"

            suggested = await llm.generate_follow_up(question, full_answer)
            suggestions_data = json.dumps({"type": "suggestions", "suggestions": suggested})
            yield f"data: {suggestions_data}\n\n"

            yield "data: [DONE]\n\n"

        return StreamingResponse(generate(), media_type="text/event-stream")

    except Exception as e:
        logger.error(f"Chat stream error: {e}")
        raise HTTPException(status_code=500, detail=str(e))


@router.post("/search", response_model=SearchResult)
async def search(query: SearchQuery):
    try:
        top_k = query.top_k or settings.TOP_K

        chunks, scores = await retriever.retrieve(
            query=query.query,
            knowledge_base_id=query.knowledge_base_id,
            top_k=top_k,
            filters=query.filters,
        )

        return SearchResult(
            chunks=chunks,
            scores=scores,
        )

    except Exception as e:
        logger.error(f"Search error: {e}")
        raise HTTPException(status_code=500, detail=str(e))
