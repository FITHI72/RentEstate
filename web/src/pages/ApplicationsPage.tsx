// Заявки: арендатор видит поданные, арендодатель — входящие с кнопками решения.
import { Link, useNavigate } from "react-router-dom";
import { useMutation, useQuery } from "@apollo/client";
import { APPROVE_APPLICATION, INCOMING_APPLICATIONS, MY_APPLICATIONS, MY_LEASES, MY_PROPERTIES, REJECT_APPLICATION } from "../api/operations";
import { errorText } from "../api/client";
import type { Application } from "../api/types";
import { APPLICATION_STATUS_LABEL } from "../api/types";
import { useAuth } from "../auth/AuthContext";
import { Badge, Empty, ErrorBox, Spinner, toneFor } from "../components/ui";
import { date, dateTime, money, plural } from "../components/format";

export default function ApplicationsPage() {
  const { user } = useAuth();
  const landlord = user?.role === "LANDLORD";
  const navigate = useNavigate();
  const query = landlord ? INCOMING_APPLICATIONS : MY_APPLICATIONS;
  const { data, loading, error } = useQuery<{ incomingApplications?: Application[]; myApplications?: Application[] }>(query);
  const refetch = [{ query }, { query: MY_LEASES }, ...(landlord ? [{ query: MY_PROPERTIES }] : [])];
  const [approve, approveState] = useMutation<{ approveApplication: { id: string } }>(APPROVE_APPLICATION, { refetchQueries: refetch });
  const [reject, rejectState] = useMutation(REJECT_APPLICATION, { refetchQueries: refetch });
  const items = (landlord ? data?.incomingApplications : data?.myApplications) ?? [];
  const busy = approveState.loading || rejectState.loading;

  return (
    <>
      <h1>{landlord ? "Входящие заявки" : "Мои заявки"}</h1>
      <ErrorBox text={(error && errorText(error)) || (approveState.error && errorText(approveState.error)) || (rejectState.error && errorText(rejectState.error))} />
      {loading && !data && <Spinner />}
      {data && items.length === 0 && (
        <Empty title="Заявок пока нет">{landlord ? "Когда арендаторы откликнутся на ваши объекты, заявки появятся здесь." : <Link to="/">Перейти в каталог</Link>}</Empty>
      )}
      <div className="list">
        {items.map((a) => (
          <div className="card app-card" key={a.id}>
            <div className="app-main">
              <div className="app-head">
                <Link to={`/properties/${a.property?.id}`} className="strong">
                  {a.property?.title ?? "Объект"}
                </Link>
                <Badge tone={toneFor[a.status]}>{APPLICATION_STATUS_LABEL[a.status]}</Badge>
              </div>
              <div className="muted">
                {a.property?.city}, {a.property?.address} · {a.property && money(a.property.pricePerMonth)} / мес.
              </div>
              <div className="app-terms">
                Заезд <b>{date(a.startDate)}</b> · срок <b>{a.months} {plural(a.months, "месяц", "месяца", "месяцев")}</b>
                {landlord ? (
                  <> · арендатор <b>{a.tenant?.fullName}</b>, {a.tenant?.phone}</>
                ) : (
                  <> · собственник <b>{a.landlord?.fullName}</b></>
                )}
              </div>
              {a.message && <blockquote className="app-message">{a.message}</blockquote>}
              <div className="muted small">Подана {dateTime(a.createdAt)}</div>
            </div>
            {landlord && a.status === "PENDING" && (
              <div className="app-actions">
                <button
                  className="btn btn-primary"
                  disabled={busy}
                  onClick={async () => {
                    try {
                      const res = await approve({ variables: { id: a.id } });
                      if (res.data) navigate(`/leases/${res.data.approveApplication.id}`);
                    } catch {
                      /* показано в ErrorBox */
                    }
                  }}
                >
                  Одобрить и заключить договор
                </button>
                <button className="btn btn-ghost" disabled={busy} onClick={() => reject({ variables: { id: a.id } }).catch(() => undefined)}>
                  Отклонить
                </button>
              </div>
            )}
          </div>
        ))}
      </div>
    </>
  );
}
