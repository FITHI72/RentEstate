// Кабинет арендодателя: список объектов, создание и редактирование, фото.
import { useEffect, useRef, useState, type FormEvent } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import { useMutation, useQuery } from "@apollo/client";
import { CREATE_PROPERTY, MY_PROPERTIES, UPDATE_PROPERTY, UPLOAD_PHOTO } from "../api/operations";
import { errorText } from "../api/client";
import type { Property, PropertyStatus, PropertyType } from "../api/types";
import { PROPERTY_STATUS_LABEL, PROPERTY_TYPE_LABEL } from "../api/types";
import { Badge, Empty, ErrorBox, PhotoPlaceholder, Spinner, toneFor } from "../components/ui";
import { money } from "../components/format";

export function MyPropertiesPage() {
  const { data, loading, error } = useQuery<{ myProperties: Property[] }>(MY_PROPERTIES);
  const items = data?.myProperties ?? [];
  return (
    <>
      <div className="section-head">
        <h1>Мои объекты</h1>
        <Link to="/my/properties/new" className="btn btn-primary">
          + Разместить объект
        </Link>
      </div>
      <ErrorBox text={error && errorText(error)} />
      {loading && !data && <Spinner />}
      {data && items.length === 0 && <Empty title="Вы ещё не разместили ни одного объекта" />}
      <div className="table-card card">
        {items.length > 0 && (
          <table className="table">
            <thead>
              <tr>
                <th></th>
                <th>Объект</th>
                <th>Тип</th>
                <th>Цена</th>
                <th>Статус</th>
                <th></th>
              </tr>
            </thead>
            <tbody>
              {items.map((p) => (
                <tr key={p.id}>
                  <td className="thumb">{p.photos[0] ? <img src={p.photos[0].url} alt="" /> : <PhotoPlaceholder />}</td>
                  <td>
                    <Link to={`/properties/${p.id}`} className="strong">
                      {p.title}
                    </Link>
                    <div className="muted">
                      {p.city}, {p.address}
                    </div>
                  </td>
                  <td>{PROPERTY_TYPE_LABEL[p.type]}</td>
                  <td className="nowrap">{money(p.pricePerMonth)}</td>
                  <td>
                    <Badge tone={toneFor[p.status]}>{PROPERTY_STATUS_LABEL[p.status]}</Badge>
                  </td>
                  <td className="right">
                    <Link to={`/my/properties/${p.id}/edit`} className="btn btn-ghost btn-sm">
                      Изменить
                    </Link>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>
    </>
  );
}

interface FormState {
  title: string;
  description: string;
  type: PropertyType;
  city: string;
  address: string;
  area: string;
  rooms: string;
  floor: string;
  pricePerMonth: string;
  deposit: string;
}

const empty: FormState = {
  title: "", description: "", type: "APARTMENT", city: "Москва", address: "",
  area: "", rooms: "1", floor: "1", pricePerMonth: "", deposit: "",
};

export function PropertyFormPage() {
  const { id } = useParams();
  const navigate = useNavigate();
  const editing = !!id;
  const { data } = useQuery<{ myProperties: Property[] }>(MY_PROPERTIES, { skip: !editing });
  const current = data?.myProperties.find((p) => p.id === id);
  const [form, setForm] = useState<FormState>(empty);
  const [status, setStatus] = useState<PropertyStatus | "">("");
  const fileRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    if (current) {
      setForm({
        title: current.title, description: current.description, type: current.type, city: current.city,
        address: current.address, area: String(current.area), rooms: String(current.rooms), floor: String(current.floor),
        pricePerMonth: String(current.pricePerMonth), deposit: String(current.deposit),
      });
      setStatus(current.status);
    }
  }, [current]);

  const [create, createState] = useMutation<{ createProperty: Property }>(CREATE_PROPERTY, { refetchQueries: [{ query: MY_PROPERTIES }] });
  const [update, updateState] = useMutation(UPDATE_PROPERTY);
  const [upload, uploadState] = useMutation(UPLOAD_PHOTO, { refetchQueries: [{ query: MY_PROPERTIES }] });

  const input = () => ({
    title: form.title, description: form.description, type: form.type, city: form.city, address: form.address,
    area: Number(form.area), rooms: Number(form.rooms), floor: Number(form.floor),
    pricePerMonth: Number(form.pricePerMonth), deposit: Number(form.deposit || 0),
  });

  const submit = async (e: FormEvent) => {
    e.preventDefault();
    try {
      if (editing) {
        const st = status && status !== "RENTED" && status !== current?.status ? status : undefined;
        await update({ variables: { id, input: input(), status: st } });
      } else {
        const res = await create({ variables: { input: input() } });
        if (res.data) navigate(`/my/properties/${res.data.createProperty.id}/edit`, { replace: true });
      }
    } catch {
      /* ошибка выводится ниже */
    }
  };

  const onFiles = async (files: FileList | null) => {
    if (!files || !id) return;
    for (const file of Array.from(files)) {
      try {
        await upload({ variables: { propertyId: id, file } });
      } catch {
        break;
      }
    }
    if (fileRef.current) fileRef.current.value = "";
  };

  const set = (k: keyof FormState) => (e: { target: { value: string } }) => setForm({ ...form, [k]: e.target.value });
  const err = createState.error || updateState.error;

  return (
    <>
      <div className="breadcrumbs">
        <Link to="/my/properties">Мои объекты</Link> / {editing ? "Редактирование" : "Новый объект"}
      </div>
      <h1>{editing ? form.title || "Редактирование" : "Разместить объект"}</h1>
      <div className="form-layout">
        <form className="card form form-grid" onSubmit={submit}>
          <label className="span-2">
            Заголовок объявления
            <input required value={form.title} onChange={set("title")} placeholder="Двухкомнатная квартира у метро" />
          </label>
          <label>
            Тип
            <select value={form.type} onChange={set("type")}>
              {Object.entries(PROPERTY_TYPE_LABEL).map(([k, v]) => (
                <option key={k} value={k}>
                  {v}
                </option>
              ))}
            </select>
          </label>
          <label>
            Город
            <input required value={form.city} onChange={set("city")} />
          </label>
          <label className="span-2">
            Адрес
            <input required value={form.address} onChange={set("address")} placeholder="ул. Примерная, 1, кв. 10" />
          </label>
          <label>
            Площадь, м²
            <input type="number" step="0.1" min="1" required value={form.area} onChange={set("area")} />
          </label>
          <label>
            Комнат
            <input type="number" min="0" required value={form.rooms} onChange={set("rooms")} />
          </label>
          <label>
            Этаж
            <input type="number" required value={form.floor} onChange={set("floor")} />
          </label>
          <label>
            Аренда в месяц, ₽
            <input type="number" min="1" required value={form.pricePerMonth} onChange={set("pricePerMonth")} />
          </label>
          <label>
            Залог, ₽
            <input type="number" min="0" value={form.deposit} onChange={set("deposit")} />
          </label>
          {editing && (
            <label>
              Статус
              <select value={status} onChange={(e) => setStatus(e.target.value as PropertyStatus)} disabled={status === "RENTED"}>
                <option value="AVAILABLE">{PROPERTY_STATUS_LABEL.AVAILABLE}</option>
                <option value="ARCHIVED">{PROPERTY_STATUS_LABEL.ARCHIVED}</option>
                {status === "RENTED" && <option value="RENTED">{PROPERTY_STATUS_LABEL.RENTED}</option>}
              </select>
            </label>
          )}
          <label className="span-2">
            Описание
            <textarea rows={4} value={form.description} onChange={set("description")} />
          </label>
          <div className="span-2">
            <ErrorBox text={err && errorText(err)} />
            {updateState.data && !updateState.loading && <div className="alert alert-success">Изменения сохранены</div>}
            <button className="btn btn-primary" disabled={createState.loading || updateState.loading}>
              {editing ? "Сохранить" : "Создать и перейти к фото"}
            </button>
          </div>
        </form>

        {editing && (
          <div className="card photos-card">
            <h3>Фотографии</h3>
            <div className="photo-grid">
              {current?.photos.map((ph) => <img key={ph.id} src={ph.url} alt="" />)}
              {current && current.photos.length === 0 && <div className="muted">Фото пока нет</div>}
            </div>
            <input ref={fileRef} type="file" accept="image/jpeg,image/png,image/webp" multiple hidden onChange={(e) => onFiles(e.target.files)} />
            <ErrorBox text={uploadState.error && errorText(uploadState.error)} />
            <button className="btn btn-ghost btn-block" onClick={() => fileRef.current?.click()} disabled={uploadState.loading}>
              {uploadState.loading ? "Загрузка…" : "Добавить фото"}
            </button>
            <div className="muted small">JPEG, PNG или WebP до 5 МБ, не более 10 фото. Файлы хранятся в MinIO.</div>
          </div>
        )}
      </div>
    </>
  );
}
