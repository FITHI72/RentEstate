// Карточка объекта: галерея, характеристики, владелец, подача заявки.
import { useState, type FormEvent } from "react";
import { Link, useParams } from "react-router-dom";
import { useMutation, useQuery } from "@apollo/client";
import { APPLY, MY_APPLICATIONS, PROPERTY_DETAILS } from "../api/operations";
import { errorText } from "../api/client";
import type { Property } from "../api/types";
import { PROPERTY_STATUS_LABEL, PROPERTY_TYPE_LABEL } from "../api/types";
import { useAuth } from "../auth/AuthContext";
import { Badge, Empty, ErrorBox, PhotoPlaceholder, Spinner, toneFor } from "../components/ui";
import { date, money } from "../components/format";

function defaultStart(): string {
  const d = new Date();
  d.setDate(d.getDate() + 7);
  return d.toISOString().slice(0, 10);
}

export default function PropertyPage() {
  const { id = "" } = useParams();
  const { user } = useAuth();
  const { data, loading, error } = useQuery<{ property: Property | null }>(PROPERTY_DETAILS, { variables: { id } });
  const [active, setActive] = useState(0);
  const [form, setForm] = useState({ startDate: defaultStart(), months: 12, message: "" });
  const [apply, applyState] = useMutation(APPLY, { refetchQueries: [{ query: MY_APPLICATIONS }] });

  if (loading && !data) return <Spinner />;
  if (error) return <ErrorBox text={errorText(error)} />;
  const p = data?.property;
  if (!p) return <Empty title="Объект не найден" />;

  const submit = (e: FormEvent) => {
    e.preventDefault();
    void apply({
      variables: { input: { propertyId: p.id, startDate: form.startDate, months: Number(form.months), message: form.message } },
    }).catch(() => undefined);
  };
  const photo = p.photos[active]?.url;

  return (
    <div className="details">
      <div className="breadcrumbs">
        <Link to="/">Каталог</Link> / {p.city}
      </div>
      <div className="details-grid">
        <div>
          <div className="gallery-main">{photo ? <img src={photo} alt={p.title} /> : <PhotoPlaceholder />}</div>
          {p.photos.length > 1 && (
            <div className="gallery-thumbs">
              {p.photos.map((ph, i) => (
                <button key={ph.id} className={i === active ? "active" : ""} onClick={() => setActive(i)}>
                  <img src={ph.url} alt="" />
                </button>
              ))}
            </div>
          )}
          <h1 className="details-title">{p.title}</h1>
          <div className="details-address">
            {p.city}, {p.address}
          </div>
          <dl className="specs">
            <div>
              <dt>Тип</dt>
              <dd>{PROPERTY_TYPE_LABEL[p.type]}</dd>
            </div>
            <div>
              <dt>Площадь</dt>
              <dd>{p.area} м²</dd>
            </div>
            <div>
              <dt>Комнат</dt>
              <dd>{p.rooms}</dd>
            </div>
            <div>
              <dt>Этаж</dt>
              <dd>{p.floor}</dd>
            </div>
          </dl>
          {p.description && <p className="details-text">{p.description}</p>}
        </div>

        <aside className="card sidebar">
          <div className="sidebar-price">
            {money(p.pricePerMonth)}
            <span> / мес.</span>
          </div>
          <div className="muted">Залог {money(p.deposit)}</div>
          <div className="sidebar-status">
            <Badge tone={toneFor[p.status]}>{PROPERTY_STATUS_LABEL[p.status]}</Badge>
            <span className="muted">опубликован {date(p.createdAt)}</span>
          </div>
          {p.owner && (
            <div className="owner">
              <div className="owner-label">Собственник</div>
              <div className="owner-name">{p.owner.fullName}</div>
              {user && <div className="muted">{p.owner.phone}</div>}
            </div>
          )}

          {p.status !== "AVAILABLE" ? null : !user ? (
            <div className="alert">
              <Link to="/login">Войдите</Link> как арендатор, чтобы подать заявку.
            </div>
          ) : user.role !== "TENANT" ? (
            <div className="alert">Заявки подают пользователи с ролью «Арендатор».</div>
          ) : applyState.data ? (
            <div className="alert alert-success">
              Заявка отправлена собственнику. Статус — в разделе <Link to="/applications">«Заявки»</Link>.
            </div>
          ) : (
            <form className="form" onSubmit={submit}>
              <h3>Заявка на аренду</h3>
              <label>
                Дата заезда
                <input type="date" required value={form.startDate} onChange={(e) => setForm({ ...form, startDate: e.target.value })} />
              </label>
              <label>
                Срок, месяцев
                <input type="number" min={1} max={36} required value={form.months}
                  onChange={(e) => setForm({ ...form, months: Number(e.target.value) })} />
              </label>
              <label>
                Сообщение собственнику
                <textarea rows={3} value={form.message} placeholder="Расскажите о себе"
                  onChange={(e) => setForm({ ...form, message: e.target.value })} />
              </label>
              <ErrorBox text={applyState.error && errorText(applyState.error)} />
              <button className="btn btn-primary btn-block" disabled={applyState.loading}>
                {applyState.loading ? "Отправка…" : "Отправить заявку"}
              </button>
            </form>
          )}
        </aside>
      </div>
    </div>
  );
}
