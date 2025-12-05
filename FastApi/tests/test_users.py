from fastapi.testclient import TestClient
from app.main import create_app


def test_create_and_list_users(monkeypatch):
    app = create_app()

    # monkeypatch DB dependency to use simple in-memory list
    fake_db = {"users": [], "next_id": 1}

    class FakeRepo:
        def __init__(self):
            self.db = fake_db

        def create(self, *, user_in):
            user = {"id": self.db["next_id"], "email": user_in.email, "full_name": user_in.full_name}
            self.db["users"].append(user)
            self.db["next_id"] += 1
            return user

        def get_by_email(self, email: str):
            for u in self.db["users"]:
                if u["email"] == email:
                    return u
            return None

        def list(self, limit: int = 100):
            return self.db["users"][:limit]

    def fake_get_user_service():
        class S:
            def __init__(self):
                self.repo = FakeRepo()
            def create_user(self, user_in):
                if self.repo.get_by_email(user_in.email):
                    raise ValueError("email already registered")
                return self.repo.create(user_in=user_in)
            def list_users(self):
                return self.repo.list()
        return S()

    monkeypatch.setattr("app.api.v1.endpoints.users.get_user_service", lambda: fake_get_user_service())

    client = TestClient(app)

    resp = client.post("/api/v1/users/", json={"email": "a@b.com", "full_name": "A B"})
    assert resp.status_code == 201
    data = resp.json()
    assert data["email"] == "a@b.com"

    resp2 = client.get("/api/v1/users/")
    assert resp2.status_code == 200
    assert len(resp2.json()) == 1
