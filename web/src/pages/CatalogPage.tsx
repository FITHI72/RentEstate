// Каталог свободных объектов с фильтрами и постраничной загрузкой.
import { useState, type FormEvent } from "react";
import { useQuery } from "@apollo/client";
import { SEARCH_PROPERTIES } from "../api/operations";
import { errorText } from "../api/client";
import type { Property, PropertyType } from "../api/types";
import { PROPERTY_TYPE_LABEL } from "../api/types";
import { Empty, ErrorBox, PropertyCard, Spinner } from "../components/ui";
import { plural } from "../components/format";

const PAGE = 9;

interface Filter {
  city?: string;
  type?: PropertyType;
  minPrice?: number;
  maxPrice?: number;
  minRooms?: number;
}

export default function CatalogPage() {
  const [form, setForm] = useState({ city: "", type: "", minPrice: "", maxPrice: "", minRooms: "" });
  const [filter, setFilter] = useState<Filter>({});
  const { data, loading, error, fetchMore } = useQuery<{ properties: { total: number; items: Property[] } }>(
    SEARCH_PROPERTIES,
    { variables: { filter, limit: PAGE, offset: 0 }, notifyOnNetworkStatusChange: true },
  );

  const apply = (e: FormEvent) => {
    e.preventDefault();
    const num = (v: string) => (v.trim() ? Number(v) : undefined);
    setFilter({
      city: form.city.trim() || undefined,
      type: (form.type || undefined) as PropertyType | undefined,
      minPrice: num(form.minPrice),
      maxPrice: num(form.maxPrice),
      minRooms: num(form.minRooms),
    });
  };
  const reset = () => {
    setForm({ city: "", type: "", minPrice: "", maxPrice: "", minRooms: "" });
    setFilter({});
  };

  const items = data?.properties.items ?? [];
  const total = data?.properties.total ?? 0;

  return (
    <>
      <section className="hero">
        <h1>Аренда жилой и коммерческой недвижимости</h1>
        <p>Объекты напрямую от собственников: заявка онлайн, договор и график платежей в личном кабинете.</p>
        <form className="filters" onSubmit={apply}>
          <label>
            Город
            <input value={form.city} onChange={(e) => setForm({ ...form, city: e.target.value })} placeholder="Москва" />
          </label>
          <label>
            Тип
            <select value={form.type} onChange={(e) => setForm({ ...form, type: e.target.value })}>
              <option value="">Любой</option>
              {Object.entries(PROPERTY_TYPE_LABEL).map(([k, v]) => (
                <option key={k} value={k}>
                  {v}
                </option>
              ))}
            </select>
          </label>
          <label>
            Цена от, ₽
            <input type="number" min={0} value={form.minPrice} onChange={(e) => setForm({ ...form, minPrice: e.target.value })} />
          </label>
          <label>
            до, ₽
            <input type="number" min={0} value={form.maxPrice} onChange={(e) => setForm({ ...form, maxPrice: e.target.value })} />
          </label>
          <label>
            Комнат от
            <input type="number" min={0} value={form.minRooms} onChange={(e) => setForm({ ...form, minRooms: e.target.value })} />
          </label>
          <div className="filters-actions">
            <button className="btn btn-primary" type="submit">
              Найти
            </button>
            <button className="btn btn-ghost" type="button" onClick={reset}>
              Сбросить
            </button>
          </div>
        </form>
      </section>

      <ErrorBox text={error && errorText(error)} />
      <div className="section-head">
        <h2>Свободные объекты</h2>
        {data && (
          <span className="muted">
            найдено {total} {plural(total, "объект", "объекта", "объектов")}
          </span>
        )}
      </div>
      {loading && !data && <Spinner />}
      {data && items.length === 0 && <Empty title="Ничего не найдено">Попробуйте изменить параметры поиска.</Empty>}
      <div className="grid">
        {items.map((p) => (
          <PropertyCard key={p.id} p={p} />
        ))}
      </div>
      {items.length < total && (
        <div className="center">
          <button
            className="btn btn-ghost"
            disabled={loading}
            onClick={() =>
              fetchMore({
                variables: { offset: items.length },
                updateQuery: (prev, { fetchMoreResult }) => ({
                  properties: {
                    ...fetchMoreResult.properties,
                    items: [...prev.properties.items, ...fetchMoreResult.properties.items],
                  },
                }),
              })
            }
          >
            Показать ещё
          </button>
        </div>
      )}
    </>
  );
}
