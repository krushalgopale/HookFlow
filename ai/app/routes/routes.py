from fastapi import APIRouter

from app.handlers.analyze import handle_analyze
from app.schemas.analyze import FailureResponse, FailureRequest

from app.handlers.investigate import handle_investigate
from app.schemas.investigate import InvestigationRequest, InvestigationResponse

from app.handlers.ask import handle_ask, handle_ask_result
from app.schemas.ask import AskRequest, AskToolResultRequest

router = APIRouter()


@router.post("/analyze", response_model=FailureResponse)
async def analyze(data: FailureRequest):
    return await handle_analyze(data)


@router.post("/investigate", response_model=InvestigationResponse)
async def investigate(data: InvestigationRequest):
    return await handle_investigate(data)


@router.post("/ask")
async def ask(data: AskRequest):
    return await handle_ask(data)


@router.post("/ask/result")
async def ask_result(data: AskToolResultRequest):
    return await handle_ask_result(data)
