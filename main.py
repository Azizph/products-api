import os
from contextlib import asynccontextmanager
from typing import Annotated

from fastapi import Depends, FastAPI, HTTPException
from sqlalchemy import event
from sqlalchemy.engine import Engine
from sqlmodel import Field, Relationship, Session, SQLModel, create_engine, select

db_file = os.getenv("DB_FILE", "products.db")
sqlite_url = f"sqlite:///{db_file}"
engine = create_engine(sqlite_url, connect_args={"check_same_thread": False})

@event.listens_for(Engine, "connect")
def set_sqlite_pragma(dbapi_connection, connection_record):
    cursor = dbapi_connection.cursor()
    cursor.execute("PRAGMA foreign_keys=ON")
    cursor.close()

class Seller(SQLModel, table=True):
    id: int | None = Field(default=None, primary_key=True)
    name: str = Field(min_length=1, index=True)
    products: list["Product"] = Relationship(back_populates="seller")

class Product(SQLModel, table=True):
    id: int | None = Field(default=None, primary_key=True)
    name: str = Field(min_length=1, index=True)
    price: float = Field(gt=0)
    seller_id: int = Field(foreign_key="seller.id")
    seller: Seller | None = Relationship(back_populates="products")

class ProductCreate(SQLModel):
    name: str = Field(min_length=1)
    price: float = Field(gt=0)
    seller_id: int

class ProductRead(SQLModel):
    id: int
    name: str
    price: float
    seller_id: int

@asynccontextmanager
async def lifespan(app: FastAPI):
    SQLModel.metadata.create_all(engine)
    yield

app = FastAPI(title="Products API", lifespan=lifespan)

def get_session():
    with Session(engine) as session:
        yield session

SessionDep = Annotated[Session, Depends(get_session)]

@app.get("/products/", response_model=list[ProductRead])
def list_products(session: SessionDep):
    return session.exec(select(Product)).all()

@app.get("/products/{product_id}", response_model=ProductRead)
def get_product(product_id: int, session: SessionDep):
    product = session.get(Product, product_id)
    if not product:
        raise HTTPException(status_code=404, detail="Product not found")
    return product

@app.post("/products/", response_model=ProductRead, status_code=201)
def create_product(product_in: ProductCreate, session: SessionDep):
    seller = session.get(Seller, product_in.seller_id)
    if not seller:
        raise HTTPException(status_code=404, detail="Seller not found")
    product = Product.model_validate(product_in)
    session.add(product)
    session.commit()
    session.refresh(product)
    return product
