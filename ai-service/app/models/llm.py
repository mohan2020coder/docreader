import json
import logging
import re
from typing import Optional, AsyncIterator
import httpx
from langchain_openai import ChatOpenAI
from app.config import settings
from app.prompts.templates import QA_PROMPT, CONDENSE_PROMPT, FOLLOW_UP_PROMPT

logger = logging.getLogger(__name__)


class BaseLLM:
    async def generate(
        self,
        question: str,
        context: str,
        history: Optional[list[dict]] = None,
    ) -> str:
        raise NotImplementedError

    async def generate_stream(
        self,
        question: str,
        context: str,
        history: Optional[list[dict]] = None,
    ) -> AsyncIterator[str]:
        raise NotImplementedError

    async def condense_question(
        self,
        question: str,
        chat_history: list[dict],
    ) -> str:
        raise NotImplementedError

    async def generate_follow_up(
        self,
        question: str,
        answer: str,
    ) -> list[str]:
        raise NotImplementedError


class OpenAILLM(BaseLLM):
    def __init__(self):
        self.llm = ChatOpenAI(
            model=settings.OPENAI_MODEL,
            api_key=settings.OPENAI_API_KEY,
            temperature=0.1,
            max_tokens=2048,
        )
        self.stream_llm = ChatOpenAI(
            model=settings.OPENAI_MODEL,
            api_key=settings.OPENAI_API_KEY,
            temperature=0.1,
            max_tokens=2048,
            streaming=True,
        )

    async def generate(
        self,
        question: str,
        context: str,
        history: Optional[list[dict]] = None,
    ) -> str:
        prompt = QA_PROMPT.format(context=context, question=question)
        messages = [{"role": "user", "content": prompt}]
        response = await self.llm.agenerate(messages=[messages])
        return response.generations[0][0].text

    async def generate_stream(
        self,
        question: str,
        context: str,
        history: Optional[list[dict]] = None,
    ) -> AsyncIterator[str]:
        prompt = QA_PROMPT.format(context=context, question=question)
        async for chunk in self.stream_llm.astream(prompt):
            yield chunk.content

    async def condense_question(
        self,
        question: str,
        chat_history: list[dict],
    ) -> str:
        if not chat_history:
            return question
        history_text = "\n".join(
            f"User: {m.get('content', '')}" if m.get("role") == "user" else f"Assistant: {m.get('content', '')}"
            for m in chat_history[-6:]
        )
        prompt = CONDENSE_PROMPT.format(chat_history=history_text, question=question)
        messages = [{"role": "user", "content": prompt}]
        response = await self.llm.agenerate(messages=[messages])
        condensed = response.generations[0][0].text.strip()
        return condensed if condensed else question

    async def generate_follow_up(
        self,
        question: str,
        answer: str,
    ) -> list[str]:
        prompt = FOLLOW_UP_PROMPT.format(question=question, answer=answer)
        messages = [{"role": "user", "content": prompt}]
        response = await self.llm.agenerate(messages=[messages])
        text = response.generations[0][0].text.strip()
        questions = []
        for line in text.split("\n"):
            line = line.strip()
            line = re.sub(r"^[\d\-*•]+\.?\s*", "", line)
            line = line.strip('"')
            if line and len(line) > 10:
                questions.append(line)
        return questions[:5]


class GeminiLLM(BaseLLM):
    def __init__(self):
        try:
            from langchain_google_genai import ChatGoogleGenerativeAI
            self.llm = ChatGoogleGenerativeAI(
                model="gemini-pro",
                google_api_key=settings.GEMINI_API_KEY,
                temperature=0.1,
                max_output_tokens=2048,
            )
        except ImportError:
            logger.error("langchain-google-genai not installed, falling back to OpenAI")
            self.llm = OpenAILLM()

    async def generate(
        self,
        question: str,
        context: str,
        history: Optional[list[dict]] = None,
    ) -> str:
        prompt = QA_PROMPT.format(context=context, question=question)
        messages = [{"role": "user", "content": prompt}]
        response = await self.llm.agenerate(messages=[messages])
        return response.generations[0][0].text

    async def generate_stream(
        self,
        question: str,
        context: str,
        history: Optional[list[dict]] = None,
    ) -> AsyncIterator[str]:
        prompt = QA_PROMPT.format(context=context, question=question)
        async for chunk in self.llm.astream(prompt):
            yield chunk.content

    async def condense_question(
        self,
        question: str,
        chat_history: list[dict],
    ) -> str:
        if not chat_history:
            return question
        history_text = "\n".join(
            f"User: {m.get('content', '')}" if m.get("role") == "user" else f"Assistant: {m.get('content', '')}"
            for m in chat_history[-6:]
        )
        prompt = CONDENSE_PROMPT.format(chat_history=history_text, question=question)
        messages = [{"role": "user", "content": prompt}]
        response = await self.llm.agenerate(messages=[messages])
        condensed = response.generations[0][0].text.strip()
        return condensed if condensed else question

    async def generate_follow_up(
        self,
        question: str,
        answer: str,
    ) -> list[str]:
        prompt = FOLLOW_UP_PROMPT.format(question=question, answer=answer)
        messages = [{"role": "user", "content": prompt}]
        response = await self.llm.agenerate(messages=[messages])
        text = response.generations[0][0].text.strip()
        questions = []
        for line in text.split("\n"):
            line = line.strip()
            line = re.sub(r"^[\d\-*•]+\.?\s*", "", line)
            line = line.strip('"')
            if line and len(line) > 10:
                questions.append(line)
        return questions[:5]


class OllamaLLM(BaseLLM):
    def __init__(self):
        self.base_url = settings.OLLAMA_BASE_URL.rstrip("/")
        self.model = settings.OLLAMA_MODEL

    async def _chat(self, prompt: str, stream: bool = False) -> str:
        async with httpx.AsyncClient(timeout=120) as client:
            payload = {
                "model": self.model,
                "messages": [{"role": "user", "content": prompt}],
                "stream": stream,
            }
            resp = await client.post(f"{self.base_url}/api/chat", json=payload)
            resp.raise_for_status()
            if stream:
                lines = resp.text.strip().split("\n")
                full = ""
                for line in lines:
                    if line.strip():
                        try:
                            data = json.loads(line)
                            full += data.get("message", {}).get("content", "")
                        except json.JSONDecodeError:
                            pass
                return full
            data = resp.json()
            return data.get("message", {}).get("content", "")

    async def _chat_stream(self, prompt: str):
        async with httpx.AsyncClient(timeout=120) as client:
            payload = {
                "model": self.model,
                "messages": [{"role": "user", "content": prompt}],
                "stream": True,
            }
            async with client.stream("POST", f"{self.base_url}/api/chat", json=payload) as resp:
                resp.raise_for_status()
                async for line in resp.aiter_lines():
                    if line.strip():
                        try:
                            data = json.loads(line)
                            content = data.get("message", {}).get("content", "")
                            if content:
                                yield content
                        except json.JSONDecodeError:
                            pass

    async def generate(
        self,
        question: str,
        context: str,
        history: Optional[list[dict]] = None,
    ) -> str:
        prompt = QA_PROMPT.format(context=context, question=question)
        return await self._chat(prompt)

    async def generate_stream(
        self,
        question: str,
        context: str,
        history: Optional[list[dict]] = None,
    ) -> AsyncIterator[str]:
        prompt = QA_PROMPT.format(context=context, question=question)
        async for chunk in self._chat_stream(prompt):
            yield chunk

    async def condense_question(
        self,
        question: str,
        chat_history: list[dict],
    ) -> str:
        if not chat_history:
            return question
        history_text = "\n".join(
            f"User: {m.get('content', '')}" if m.get("role") == "user" else f"Assistant: {m.get('content', '')}"
            for m in chat_history[-6:]
        )
        prompt = CONDENSE_PROMPT.format(chat_history=history_text, question=question)
        return await self._chat(prompt)

    async def generate_follow_up(
        self,
        question: str,
        answer: str,
    ) -> list[str]:
        prompt = FOLLOW_UP_PROMPT.format(question=question, answer=answer)
        text = await self._chat(prompt)
        questions = []
        for line in text.split("\n"):
            line = line.strip()
            line = re.sub(r"^[\d\-*•]+\.?\s*", "", line)
            line = line.strip('"')
            if line and len(line) > 10:
                questions.append(line)
        return questions[:5]


def get_llm() -> BaseLLM:
    provider = settings.LLM_PROVIDER.lower()
    if provider == "gemini":
        return GeminiLLM()
    if provider == "ollama":
        return OllamaLLM()
    return OpenAILLM()
