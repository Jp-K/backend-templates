from pydantic import BaseSettings, Field

class Settings(BaseSettings):
    PROJECT_NAME: str = "fastapi-app"
    DATABASE_URL: str = Field(..., env="DATABASE_URL")
    APP_HOST: str = Field("0.0.0.0", env="APP_HOST")
    APP_PORT: int = Field(8000, env="APP_PORT")
    LOG_LEVEL: str = Field("info", env="LOG_LEVEL")

    class Config:
        env_file = ".env"

settings = Settings()
