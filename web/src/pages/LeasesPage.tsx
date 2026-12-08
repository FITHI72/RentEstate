// Договоры аренды и график платежей.
import { Link, useParams } from "react-router-dom";
import { useMutation, useQuery } from "@apollo/client";
import { LEASE, MY_LEASES, PAY_PAYMENT } from "../api/operations";
import { errorText } from "../api/client";
import type { Lease } from "../api/types";
import { LEASE_STATUS_LABEL, PAYMENT_STATUS_LABEL } from "../api/types";
import { useAuth } from "../auth/AuthContext";
import { Badge, Empty, ErrorBox, Spinner, toneFor } from "../components/ui";
import { date, dateTime, money, period } from "../components/format";

export function LeasesPage() {
  const { data, loading, error } = useQuery<{ myLeases: Lease[] }>(MY_LEASES);
  const items = data?.myLeases ?? [];
  return (
    <>
      <h1>Договоры аренды</h1>
      <ErrorBox text={error && errorText(error)} />
      {loading && !data && <Spinner />}
      {data && items.length === 0 && <Empty title="Договоров пока нет">Договор заключается, когда собственник одобряет заявку.</Empty>}
      <div className="list">
        {items.map((l) => {
          const paid = l.payments.filter((p) => p.status === "PAID").length;
          const next = l.payments.find((p) => p.status !== "PAID");
          return (
            <Link to={`/leases/${l.id}`} className="card lease-row" key={l.id}>
              <div>
                <div className="strong">Договор № {l.number}</div>
                <div className="muted">
                  {l.property?.title} · {l.property?.city}
                </div>
              </div>
              <div className="lease-col">
                <span className="muted small">Срок</span>
                {date(l.startDate)} — {date(l.endDate)}
              </div>
              <div className="lease-col">
                <span className="muted small">Оплачено</span>
                {paid} из {l.payments.length}
              </div>
              <div className="lease-col">
                <span className="muted small">Следующий платёж</span>
                {next ? `${money(next.amount)} до ${date(next.dueDate)}` : "—"}
              </div>
              <Badge tone={toneFor[l.status]}>{LEASE_STATUS_LABEL[l.status]}</Badge>
            </Link>
          );
        })}
      </div>
    </>
  );
}

export function LeaseDetailsPage() {
  const { id = "" } = useParams();
  const { user } = useAuth();
  const { data, loading, error } = useQuery<{ lease: Lease }>(LEASE, { variables: { id } });
  const [pay, payState] = useMutation(PAY_PAYMENT, { refetchQueries: [{ query: MY_LEASES }] });

  if (loading && !data) return <Spinner />;
  if (error) return <ErrorBox text={errorText(error)} />;
  const l = data?.lease;
  if (!l) return <Empty title="Договор не найден" />;
  const isTenant = user?.id === l.tenant?.id;
  const paidSum = l.payments.filter((p) => p.status === "PAID").reduce((s, p) => s + p.amount, 0);
  const total = l.payments.reduce((s, p) => s + p.amount, 0);

  return (
    <>
      <div className="breadcrumbs">
        <Link to="/leases">Договоры</Link> / № {l.number}
      </div>
      <div className="section-head">
        <h1>Договор аренды № {l.number}</h1>
        <Badge tone={toneFor[l.status]}>{LEASE_STATUS_LABEL[l.status]}</Badge>
      </div>
      <div className="lease-summary">
        <div className="card kv">
          <span>Объект</span>
          <Link to={`/properties/${l.property?.id}`} className="strong">
            {l.property?.title}
          </Link>
          <span className="muted">
            {l.property?.city}, {l.property?.address}
          </span>
        </div>
        <div className="card kv">
          <span>Арендодатель</span>
          <b>{l.landlord?.fullName}</b>
          <span className="muted">{l.landlord?.phone}</span>
        </div>
        <div className="card kv">
          <span>Арендатор</span>
          <b>{l.tenant?.fullName}</b>
          <span className="muted">{l.tenant?.phone}</span>
        </div>
        <div className="card kv">
          <span>Условия</span>
          <b>{money(l.monthlyRent)} / мес.</b>
          <span className="muted">
            залог {money(l.deposit)} · {date(l.startDate)} — {date(l.endDate)}
          </span>
        </div>
      </div>

      <div className="section-head">
        <h2>График платежей</h2>
        <span className="muted">
          оплачено {money(paidSum)} из {money(total)}
        </span>
      </div>
      <div className="progress">
        <div style={{ width: `${total ? (paidSum / total) * 100 : 0}%` }} />
      </div>
      <ErrorBox text={payState.error && errorText(payState.error)} />
      <div className="table-card card">
        <table className="table">
          <thead>
            <tr>
              <th>Период</th>
              <th>Срок оплаты</th>
              <th>Сумма</th>
              <th>Статус</th>
              <th>Оплачен</th>
              <th></th>
            </tr>
          </thead>
          <tbody>
            {l.payments.map((p) => (
              <tr key={p.id}>
                <td className="cap">{period(p.period)}</td>
                <td>{date(p.dueDate)}</td>
                <td className="nowrap">{money(p.amount)}</td>
                <td>
                  <Badge tone={toneFor[p.status]}>{PAYMENT_STATUS_LABEL[p.status]}</Badge>
                </td>
                <td className="muted">{p.paidAt ? dateTime(p.paidAt) : "—"}</td>
                <td className="right">
                  {isTenant && p.status !== "PAID" && l.status === "ACTIVE" && (
                    <button className="btn btn-primary btn-sm" disabled={payState.loading}
                      onClick={() => pay({ variables: { id: p.id } }).catch(() => undefined)}>
                      Оплатить
                    </button>
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <p className="muted small">
        Оплата в прототипе имитируется. Сведения о договоре и поступивших платежах автоматически передаются в 1С:Бухгалтерию.
      </p>
    </>
  );
}
