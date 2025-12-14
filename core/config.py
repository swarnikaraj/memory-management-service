

from pydantic_settings import BaseSettings,SettingsConfigDict
 
class Settings(BaseSettings):
    rate_limit :int =5
    capacity:int=100
    debug: bool= True

    model_config=SettingsConfigDict(
        env_file=".env",
        extra="ignore"
    )


settings=Settings()
