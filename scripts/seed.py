#!/usr/bin/env python3
"""Заполнение системы демонстрационными данными через GraphQL API шлюза.

Запуск: python scripts/seed.py [http://localhost:3000]
Создаёт арендодателей, арендаторов, объекты с фото, заявки, договор и платёж.
Используется только стандартная библиотека Python.
"""
import datetime
import json
import os
import sys
import urllib.error
import urllib.request
import uuid

GW = (sys.argv[1] if len(sys.argv) > 1 else "http://localhost:3000").rstrip("/")
IMG = os.path.join(os.path.dirname(os.path.abspath(__file__)), "seed-images")
PASSWORD = "demo123"


def gql(query, variables=None, token=None):
    headers = {"Content-Type": "application/json"}
    if token:
        headers["Authorization"] = "Bearer " + token
    req = urllib.request.Request(GW + "/graphql", json.dumps({"query": query, "variables": variables or {}}).encode(), headers)
    try:
        resp = json.load(urllib.request.urlopen(req))
    except urllib.error.HTTPError as e:
        resp = json.load(e)
    if resp.get("errors"):
        raise RuntimeError(resp["errors"][0]["message"])
    return resp["data"]


def upload(token, property_id, path):
    boundary = uuid.uuid4().hex
    ops = json.dumps({"query": "mutation($p:ID!,$f:Upload!){uploadPropertyPhoto(propertyId:$p,file:$f){id}}",
                      "variables": {"p": property_id, "f": None}})
    with open(path, "rb") as f:
        data = f.read()
    body = (f"--{boundary}\r\nContent-Disposition: form-data; name=\"operations\"\r\n\r\n{ops}\r\n"
            f"--{boundary}\r\nContent-Disposition: form-data; name=\"map\"\r\n\r\n{{\"0\":[\"variables.f\"]}}\r\n"
            f"--{boundary}\r\nContent-Disposition: form-data; name=\"0\"; filename=\"{os.path.basename(path)}\"\r\n"
            f"Content-Type: image/jpeg\r\n\r\n").encode() + data + f"\r\n--{boundary}--\r\n".encode()
    req = urllib.request.Request(GW + "/graphql", body, {
        "Content-Type": "multipart/form-data; boundary=" + boundary, "Authorization": "Bearer " + token})
    resp = json.load(urllib.request.urlopen(req))
    if resp.get("errors"):
        raise RuntimeError(resp["errors"][0]["message"])


def account(email, name, phone, role):
    try:
        d = gql("mutation($i:RegisterInput!){register(input:$i){token user{id}}}",
                {"i": {"email": email, "password": PASSWORD, "fullName": name, "phone": phone, "role": role}})
        return d["register"]["token"]
    except RuntimeError:
        d = gql("mutation($e:String!,$p:String!){login(email:$e,password:$p){token}}", {"e": email, "p": PASSWORD})
        return d["login"]["token"]


CREATE = "mutation($i:PropertyInput!){createProperty(input:$i){id}}"

landlords = {
    "petrov": account("petrov@rentestate.demo", "Петров Иван Сергеевич", "+7 916 120-45-67", "LANDLORD"),
    "orlova": account("orlova@rentestate.demo", "Орлова Мария Андреевна", "+7 925 300-11-22", "LANDLORD"),
}
tenants = {
    "sidorova": account("sidorova@rentestate.demo", "Сидорова Анна Павловна", "+7 903 555-44-33", "TENANT"),
    "kuznetsov": account("kuznetsov@rentestate.demo", "Кузнецов Дмитрий Олегович", "+7 977 222-88-99", "TENANT"),
}

properties = [
    ("petrov", {"title": "Двухкомнатная квартира у метро «Проспект Вернадского»", "type": "APARTMENT", "city": "Москва",
                "address": "пр-т Вернадского, 78, кв. 41", "area": 54.5, "rooms": 2, "floor": 7, "pricePerMonth": 65000, "deposit": 65000,
                "description": "Светлая квартира после ремонта 2025 года. Две изолированные комнаты, кухня 9 м², застеклённый балкон. "
                               "5 минут пешком до метро, рядом РТУ МИРЭА и парк."}, ["living1", "bed1", "kitchen1", "facade1"]),
    ("petrov", {"title": "Студия в новом ЖК рядом с парком", "type": "APARTMENT", "city": "Москва",
                "address": "ул. Академика Анохина, 6, кв. 115", "area": 28.0, "rooms": 1, "floor": 12, "pricePerMonth": 42000, "deposit": 42000,
                "description": "Уютная студия с мебелью и техникой. Подходит для одного человека или пары."}, ["living3", "facade2"]),
    ("orlova", {"title": "Трёхкомнатная квартира для семьи", "type": "APARTMENT", "city": "Москва",
                "address": "Ленинский пр-т, 120, кв. 8", "area": 78.3, "rooms": 3, "floor": 4, "pricePerMonth": 89000, "deposit": 89000,
                "description": "Просторная квартира в кирпичном доме, рядом школа и детский сад. Можно с детьми."}, ["living2", "bed2", "kitchen2", "facade3"]),
    ("orlova", {"title": "Загородный дом с участком 10 соток", "type": "HOUSE", "city": "Одинцово",
                "address": "д. Глазынино, ул. Лесная, 14", "area": 142.0, "rooms": 4, "floor": 1, "pricePerMonth": 120000, "deposit": 120000,
                "description": "Двухэтажный дом с газовым отоплением, баня, парковка на 2 машины."}, ["house1", "living2"]),
    ("petrov", {"title": "Комната в двухкомнатной квартире", "type": "ROOM", "city": "Москва",
                "address": "ул. Профсоюзная, 104, кв. 33", "area": 16.0, "rooms": 1, "floor": 3, "pricePerMonth": 25000, "deposit": 15000,
                "description": "Комната для студента, соседка — тихая девушка. Интернет включён в стоимость."}, ["bed1"]),
    ("orlova", {"title": "Помещение свободного назначения на первой линии", "type": "COMMERCIAL", "city": "Москва",
                "address": "ул. Вавилова, 55", "area": 64.0, "rooms": 2, "floor": 1, "pricePerMonth": 150000, "deposit": 300000,
                "description": "Витринные окна, отдельный вход, высокий пешеходный трафик. Под кафе, офис или шоурум."}, ["office1"]),
    ("orlova", {"title": "Коттедж у озера", "type": "HOUSE", "city": "Истра",
                "address": "КП «Лесные дали», 3", "area": 115.0, "rooms": 3, "floor": 2, "pricePerMonth": 95000, "deposit": 95000,
                "description": "Дом для круглогодичного проживания, собственный выход к озеру."}, ["house2", "living3"]),
]

ids = []
for owner, data, photos in properties:
    pid = gql(CREATE, {"i": data}, landlords[owner])["createProperty"]["id"]
    for name in photos:
        upload(landlords[owner], pid, os.path.join(IMG, name + ".jpg"))
    ids.append(pid)
    print("объект:", data["title"])

start = lambda days: (datetime.date.today() + datetime.timedelta(days=days)).isoformat()
APPLY = "mutation($i:ApplyInput!){applyForProperty(input:$i){id}}"

# 1) Сидорова → двухкомнатная (Петров одобряет → договор, оплата первого месяца)
a1 = gql(APPLY, {"i": {"propertyId": ids[0], "startDate": start(5), "months": 11,
                       "message": "Добрый день! Ищем квартиру с мужем на длительный срок, без животных, работаем в ИТ."}},
         tenants["sidorova"])["applyForProperty"]["id"]
lease = gql("mutation($id:ID!){approveApplication(id:$id){id number payments{id}}}", {"id": a1}, landlords["petrov"])["approveApplication"]
gql("mutation($id:ID!){payPayment(id:$id){id}}", {"id": lease["payments"][0]["id"]}, tenants["sidorova"])
print("договор:", lease["number"])

# 2) Кузнецов → трёхкомнатная (ожидает решения Орловой) и студия (ожидает решения Петрова)
gql(APPLY, {"i": {"propertyId": ids[2], "startDate": start(14), "months": 12,
                  "message": "Семья из трёх человек, ребёнку 6 лет. Готовы внести залог сразу."}}, tenants["kuznetsov"])
gql(APPLY, {"i": {"propertyId": ids[1], "startDate": start(10), "months": 6,
                  "message": "Студент магистратуры, нужна студия на семестр."}}, tenants["kuznetsov"])
print("готово. Пароль всех демо-пользователей:", PASSWORD)
