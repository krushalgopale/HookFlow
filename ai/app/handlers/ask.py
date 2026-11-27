from fastapi import HTTPException
from openai import OpenAIError
from pydantic import ValidationError

from app.schemas.ask import AskRequest, AskToolResultRequest
from app.services.ask import (
    ask_hookflow,
    complete_ask_with_tool_result,
)


async def handle_ask(data: AskRequest) -> dict:
    try:
        return await ask_hookflow(data)
    except RuntimeError as exc:
        raise HTTPException(
            status_code=500,
            detail="AI service configuration is missing",
        ) from exc
    except OpenAIError as exc:

        print(f"Groq API error: {type(exc).__name__}: {exc!r}")
        raise HTTPException(
            status_code=502,
            detail="The AI provider request failed",
        ) from exc
    except (ValueError, ValidationError) as exc:
        raise HTTPException(
            status_code=502,
            detail="The AI provider returned an invalid response",
        ) from exc


async def handle_ask_result(data: AskToolResultRequest) -> dict:
    try:
        return await complete_ask_with_tool_result(data)
    except RuntimeError as exc:
        raise HTTPException(
            status_code=500,
            detail="AI service configuration is missing",
        ) from exc
    except OpenAIError as exc:
        raise HTTPException(
            status_code=502,
            detail="The AI provider request failed",
        ) from exc
    except (ValueError, ValidationError) as exc:
        raise HTTPException(
            status_code=400,
            detail="Invalid tool result request",
        ) from exc

