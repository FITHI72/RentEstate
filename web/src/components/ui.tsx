// Небольшие переиспользуемые компоненты интерфейса.
import type { ReactNode } from "react";
import { Link } from "react-router-dom";
import type { Property } from "../api/types";
import { PROPERTY_TYPE_LABEL } from "../api/types";
import { money } from "./format";

type Tone = "green" | "amber" | "red" | "gray" | "blue";

export function Badge({ tone, children }: { tone: Tone; children: ReactNode }) {
  return <span className={`badge badge-${tone}`}>{children}</span>;
}

export const toneFor: Record<string, Tone> = {
  AVAILABLE: "green",
  RENTED: "blue",
  ARCHIVED: "gray",
  PENDING: "amber",
  APPROVED: "green",
  REJECTED: "red",
  ACTIVE: "green",
  COMPLETED: "gray",
  TERMINATED: "red",
  PAID: "green",
  OVERDUE: "red",
  sent: "green",
  retrying: "amber",
  failed: "red",
};

export function ErrorBox({ text }: { text?: string }) {
  if (!text) return null;
  return (
    <div className="alert alert-error" role="alert">
      {text}
    </div>
  );
}

export function Spinner({ label = "Загрузка…" }: { label?: string }) {
  return (
    <div className="spinner">
      <span className="spinner-dot" />
      {label}
    </div>
  );
}

export function Empty({ title, children }: { title: string; children?: ReactNode }) {
  return (
    <div className="empty">
      <div className="empty-title">{title}</div>
      {children && <div className="empty-text">{children}</div>}
    </div>
  );
}

export function PhotoPlaceholder() {
  return (
    <div className="photo-placeholder" aria-hidden>
      <svg viewBox="0 0 64 48" width="64" height="48">
        <path d="M8 26 32 8l24 18v18H40V30H24v14H8z" fill="none" stroke="currentColor" strokeWidth="3" strokeLinejoin="round" />
      </svg>
    </div>
  );
}

export function PropertyCard({ p }: { p: Property }) {
  const cover = p.photos[0]?.url;
  return (
    <Link to={`/properties/${p.id}`} className="card property-card">
      <div className="property-cover">
        {cover ? <img src={cover} alt={p.title} loading="lazy" /> : <PhotoPlaceholder />}
        <span className="property-type">{PROPERTY_TYPE_LABEL[p.type]}</span>
      </div>
      <div className="property-body">
        <div className="property-price">
          {money(p.pricePerMonth)} <span>/ мес.</span>
        </div>
        <div className="property-title">{p.title}</div>
        <div className="property-meta">
          {p.rooms > 0 ? `${p.rooms}-комн. · ` : ""}
          {p.area} м² · {p.floor} этаж
        </div>
        <div className="property-address">
          {p.city}, {p.address}
        </div>
      </div>
    </Link>
  );
}
