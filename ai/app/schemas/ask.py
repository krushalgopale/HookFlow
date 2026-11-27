
from typing import Literal

from pydantic import BaseModel, ConfigDict, Field


class AskRequest(BaseModel):
    model_config = ConfigDict(extra="forbid")

    question: str = Field(min_length=1, max_length=1000)
    environment_id: str = Field(min_length=1, max_length=100)


class AskToolCall(BaseModel):
    model_config = ConfigDict(extra="forbid")

    tool_call_id: str = Field(min_length=1, max_length=200)
    tool_name: str = Field(min_length=1, max_length=100)
    arguments: dict


class AskToolResult(BaseModel):
    model_config = ConfigDict(extra="forbid")

    tool_call_id: str = Field(min_length=1, max_length=200)
    result: dict


class AskResponse(BaseModel):
    model_config = ConfigDict(extra="forbid")

    type: Literal["answer", "tool_calls"]
    answer: str | None = None
    tool_calls: list[AskToolCall] = Field(default_factory=list)

    # Preserve the conversation for subsequent rounds.
    messages: list[dict] = Field(default_factory=list)


class AskToolResultRequest(BaseModel):
    model_config = ConfigDict(extra="forbid")

    # Conversation history from the previous AI response.
    messages: list[dict] = Field(min_length=2)

    # Results returned by Go for the previous round.
    results: list[AskToolResult] = Field(min_length=1, max_length=5)
    allow_tool_calls: bool = True

