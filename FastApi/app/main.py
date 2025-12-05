from fastapi import FastAPI
from .api.v1 import router as api_v1_router
from .core.config import settings

def create_app() -> FastAPI:
    app = FastAPI(title=settings.PROJECT_NAME)
    app.include_router(api_v1_router, prefix="/api/v1")
    return app

app = create_app()
