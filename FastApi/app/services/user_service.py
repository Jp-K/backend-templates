from ..repositories.user_repo import UserRepository
from ..schemas.user import UserCreate
from sqlalchemy.orm import Session
from ..models.user import User

class UserService:
    def __init__(self, db: Session):
        self.repo = UserRepository(db)

    def create_user(self, user_in: UserCreate) -> User:
        existing = self.repo.get_by_email(user_in.email)
        if existing:
            raise ValueError("email already registered")
        return self.repo.create(user_in=user_in)

    def list_users(self, limit: int = 100):
        return self.repo.list(limit=limit)
