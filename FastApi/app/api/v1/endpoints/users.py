from fastapi import APIRouter, Depends, HTTPException, status
from typing import List
from schemas.user import UserCreate, UserRead
from db.session import get_db
from services.user_service import UserService
from sqlalchemy.orm import Session

router = APIRouter()

def get_user_service(db: Session = Depends(get_db)) -> UserService:
    return UserService(db)


@router.post("/", response_model=UserRead, status_code=status.HTTP_201_CREATED)
def create_user(*, user_in: UserCreate, service: UserService = Depends(get_user_service)):
    try:
        user = service.create_user(user_in)
    except ValueError as e:
        raise HTTPException(status_code=400, detail=str(e))
    return user


@router.get("/", response_model=List[UserRead])
def list_users(service: UserService = Depends(get_user_service)):
    return service.list_users()
