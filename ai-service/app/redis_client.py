import json
import logging
from typing import Optional
import redis.asyncio as aioredis
from app.config import settings

logger = logging.getLogger(__name__)


class RedisClient:
    _instance: Optional["RedisClient"] = None
    _client: Optional[aioredis.Redis] = None

    def __new__(cls) -> "RedisClient":
        if cls._instance is None:
            cls._instance = super().__new__(cls)
        return cls._instance

    async def connect(self) -> aioredis.Redis:
        if self._client is None:
            try:
                self._client = aioredis.from_url(
                    settings.redis_url,
                    decode_responses=True,
                    socket_connect_timeout=5,
                    socket_timeout=5,
                )
                await self._client.ping()
                logger.info("Connected to Redis")
            except Exception as e:
                logger.error(f"Failed to connect to Redis: {e}")
                raise
        return self._client

    async def disconnect(self) -> None:
        if self._client:
            await self._client.close()
            self._client = None
            logger.info("Disconnected from Redis")

    @property
    async def client(self) -> aioredis.Redis:
        if self._client is None:
            return await self.connect()
        return self._client

    async def enqueue_job(self, queue: str, job_data: dict) -> None:
        c = await self.client
        await c.lpush(queue, json.dumps(job_data))
        logger.debug(f"Enqueued job to {queue}: {job_data.get('job_id')}")

    async def dequeue_job(self, queue: str, timeout: int = 5) -> Optional[dict]:
        c = await self.client
        result = await c.brpop(queue, timeout=timeout)
        if result is None:
            return None
        _, data = result
        return json.loads(data)

    async def ack_job(self, queue: str, job_id: str) -> None:
        c = await self.client
        await c.hdel(f"{queue}:processing", job_id)
        logger.debug(f"Acknowledged job {job_id} from {queue}")

    async def get_queue_length(self, queue: str) -> int:
        c = await self.client
        return await c.llen(queue)

    async def set_job_status(self, job_id: str, status: str, progress: float = 0.0, error: Optional[str] = None) -> None:
        c = await self.client
        data = {"status": status, "progress": progress}
        if error:
            data["error"] = error
        await c.hset(f"job:{job_id}", mapping=data)

    async def get_job_status(self, job_id: str) -> Optional[dict]:
        c = await self.client
        data = await c.hgetall(f"job:{job_id}")
        if not data:
            return None
        return data


redis_client = RedisClient()
