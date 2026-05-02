import { useEffect, useMemo, useState } from "react";
import type { ApiClient } from "../api/client";
import type { RoomActivityItem, TestMember } from "../types";

type Actor =
  | { actor_type: "user"; label: string }
  | { actor_type: "test_member"; test_member_id: string; label: string };

export function VotingPage({
  api,
  token,
  roomId,
  onBack
}: {
  api: ApiClient;
  token: string;
  roomId: string;
  onBack: () => void;
}) {
  const [items, setItems] = useState<RoomActivityItem[]>([]);
  const [tests, setTests] = useState<TestMember[]>([]);
  const [status, setStatus] = useState("");
  const [actorIdx, setActorIdx] = useState(0);

  const actors: Actor[] = useMemo(() => {
    const a: Actor[] = [{ actor_type: "user", label: "Я" }];
    for (const t of tests) a.push({ actor_type: "test_member", test_member_id: t.id, label: t.name });
    return a;
  }, [tests]);

  const load = async () => {
    setStatus("");
    try {
      const [acts, tms] = await Promise.all([api.listRoomActivities(token, roomId), api.listTestMembers(token, roomId)]);
      setItems(acts);
      setTests(tms);
    } catch (e: any) {
      setStatus(e.message || "Ошибка");
    }
  };

  useEffect(() => {
    void load();
  }, [roomId]);

  const vote = async (activityId: string, value: "like" | "dislike") => {
    setStatus("");
    try {
      const actor = actors[actorIdx] || actors[0];
      const payload: any = { actor_type: actor.actor_type, value };
      if (actor.actor_type === "test_member") payload.test_member_id = actor.test_member_id;
      await api.swipe(token, roomId, activityId, payload);
      await load();
    } catch (e: any) {
      setStatus(e.message || "Ошибка");
    }
  };

  return (
    <>
      <div className="row">
        <button className="btn" onClick={onBack}>
          ← Назад
        </button>
        <div className="row">
          <span className="muted">Актер:</span>
          <select className="input" value={actorIdx} onChange={(e) => setActorIdx(parseInt(e.target.value, 10))}>
            {actors.map((a, i) => (
              <option key={i} value={i}>
                {a.label}
              </option>
            ))}
          </select>
        </div>
      </div>

      <h2>Голосование</h2>
      {items.length === 0 && <p className="muted">Нет активностей.</p>}

      <div className="grid">
        {items.map((it) => (
          <div key={it.activity.id} className="card">
            <div className="row spaceBetween">
              <div>
                <div className="listTitle">{it.activity.title}</div>
                <div className="muted">{it.activity_group?.title || "Без категории"}</div>
              </div>
              <span className={it.is_matched ? "badge badgeOk" : "badge"}>{it.is_matched ? "matched" : "pending"}</span>
            </div>

            <p className="muted">
              likes {it.likes_count} · dislikes {it.dislikes_count} · members {it.members_count} · required {it.required_likes}
            </p>

            {it.pending_voters.length > 0 && <p className="muted">Ожидаем: {it.pending_voters.join(", ")}</p>}

            <div className="row">
              <button className="btn btn-primary" onClick={() => vote(it.activity.id, "like")}>
                Like
              </button>
              <button className="btn btn-danger" onClick={() => vote(it.activity.id, "dislike")}>
                Dislike
              </button>
            </div>
          </div>
        ))}
      </div>

      {status && <p className="muted">{status}</p>}
    </>
  );
}

