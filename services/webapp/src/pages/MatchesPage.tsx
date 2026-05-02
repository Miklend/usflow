import { useEffect, useState } from "react";
import type { ApiClient } from "../api/client";
import type { Match } from "../types";

export function MatchesPage({ api, token, roomId, onBack }: { api: ApiClient; token: string; roomId: string; onBack: () => void }) {
  const [items, setItems] = useState<Match[]>([]);
  const [status, setStatus] = useState("");

  useEffect(() => {
    (async () => {
      setStatus("");
      try {
        setItems(await api.listMatches(token, roomId));
      } catch (e: any) {
        setStatus(e.message || "Ошибка");
      }
    })();
  }, [roomId]);

  return (
    <>
      <div className="row">
        <button className="btn" onClick={onBack}>
          ← Назад
        </button>
      </div>
      <h2>История матчей</h2>
      {items.length === 0 && <p className="muted">Матчей пока нет.</p>}
      <div className="list">
        {items.map((m) => (
          <div key={m.id} className="listRow">
            <div>
              <div className="listTitle">{m.activity_id}</div>
              <div className="muted">
                likes {m.likes_count} / {m.members_count} · {new Date(m.created_at).toLocaleString()}
              </div>
            </div>
          </div>
        ))}
      </div>
      {status && <p className="muted">{status}</p>}
    </>
  );
}

