from sqlalchemy.orm import Session
from ..models.user import User
from ..schemas.user import UserCreate

class UserRepository:
    def __init__(self, db: Session):
        self.db = db

    def create(self, *, user_in: UserCreate) -> User:
        db_user = User(email=user_in.email, full_name=user_in.full_name)
        self.db.add(db_user)
        self.db.commit()
        self.db.refresh(db_user)
        return db_user

    def get_by_email(self, email: str) -> User | None:
        return self.db.query(User).filter(User.email == email).first()

    def list(self, limit: int = 100):
        return self.db.query(User).limit(limit).all()
