// Журнал обмена с 1С:Бухгалтерия (для администратора агентства).
import { useQuery } from "@apollo/client";
import { SYNC_LOG } from "../api/operations";
import { errorText } from "../api/client";
import type { SyncRecord } from "../api/types";
import { Badge, Empty, ErrorBox, Spinner, toneFor } from "../components/ui";
import { dateTime } from "../components/format";

const EVENT_LABEL: Record<string, string> = {
  "lease.signed": "Договор заключён",
  "payment.paid": "Платёж получен",
};

const STATUS_LABEL: Record<string, string> = { sent: "Выгружено", retrying: "Повтор", failed: "Ошибка" };

export default function AdminSyncPage() {
  const { data, loading, error, refetch } = useQuery<{ syncLog: SyncRecord[] }>(SYNC_LOG, {
    variables: { limit: 100 },
    pollInterval: 5000,
  });
  const items = data?.syncLog ?? [];
  return (
    <>
      <div className="section-head">
        <h1>Обмен с 1С:Бухгалтерия</h1>
        <button className="btn btn-ghost btn-sm" onClick={() => refetch()}>
          Обновить
        </button>
      </div>
      <p className="muted">
        События из RabbitMQ обрабатываются integration-service и выгружаются в 1С через OData: контрагенты, договоры
        контрагентов и документы «Поступление на расчётный счёт».
      </p>
      <ErrorBox text={error && errorText(error)} />
      {loading && !data && <Spinner />}
      {data && items.length === 0 && <Empty title="Обменов ещё не было" />}
      {items.length > 0 && (
        <div className="table-card card">
          <table className="table">
            <thead>
              <tr>
                <th>Время</th>
                <th>Событие</th>
                <th>Объект 1С</th>
                <th>Ref_Key</th>
                <th>Попыток</th>
                <th>Статус</th>
              </tr>
            </thead>
            <tbody>
              {items.map((r) => (
                <tr key={r.id}>
                  <td className="nowrap">{dateTime(r.createdAt)}</td>
                  <td>{EVENT_LABEL[r.eventType] ?? r.eventType}</td>
                  <td className="mono">{r.onecObject}</td>
                  <td className="mono small">{r.onecRef || "—"}</td>
                  <td>{r.attempts}</td>
                  <td>
                    <Badge tone={toneFor[r.status] ?? "gray"}>{STATUS_LABEL[r.status] ?? r.status}</Badge>
                    {r.error && <div className="muted small">{r.error}</div>}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </>
  );
}
