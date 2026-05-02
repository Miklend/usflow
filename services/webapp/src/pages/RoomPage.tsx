import { useEffect, useState } from "react";
import type { ApiClient } from "../api/client";
import type { Room, RoomActivityItem, RoomMember, TestMember } from "../types";

export function RoomPage({
  api,
  token,
  roomId,
  onBack,
  onVoting,
  onMatches
}: {
  api: ApiClient;
  token: string;
  roomId: string;
  onBack: () => void;
  onVoting: () => void;
  onMatches: () => void;
}) {
  const [room, setRoom] = useState<Room | null>(null);
  const [members, setMembers] = useState<RoomMember[]>([]);
  const [tests, setTests] = useState<TestMember[]>([]);
  const [activities, setActivities] = useState<RoomActivityItem[]>([]);
  const [newTestName, setNewTestName] = useState("Аня");
  const [status, setStatus] = useState("");

  const load = async () => {
    setStatus("");
    try {
      const [r, ms, tms, acts] = await Promise.all([
        api.getRoom(token, roomId),
        api.listRoomMembers(token, roomId),
        api.listTestMembers(token, roomId),
        api.listRoomActivities(token, roomId)
      ]);
      setRoom(r);
      setMembers(ms);
      setTests(tms);
      setActivities(acts);
    } catch (e: any) {
      setStatus(e.message || "Ошибка");
    }
  };

  useEffect(() => {
    void load();
  }, [roomId]);

  const addTest = async () => {
    setStatus("");
    try {
      await api.createTestMember(token, roomId, newTestName);
      setNewTestName("");
      await load();
    } catch (e: any) {
      setStatus(e.message || "Ошибка");
    }
  };

  const delTest = async (id: string) => {
    setStatus("");
    try {
      await api.deleteTestMember(token, id);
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
        <button className="btn btn-primary" onClick={onVoting}>
          Голосовать
        </button>
        <button className="btn" onClick={onMatches}>
          История матчей
        </button>
      </div>

      <h2>{room?.title || "Комната"}</h2>

      <div className="grid">
        <div className="card">
          <h3>Участники</h3>
          <ul>
            {members
              .filter((m) => m.status === "active")
              .map((m) => (
                <li key={m.id}>
                  {m.user_name} <span className="muted">({m.role})</span>
                </li>
              ))}
          </ul>
        </div>

        <div className="card">
          <h3>Test members</h3>
          <div className="row">
            <input className="input" value={newTestName} onChange={(e) => setNewTestName(e.target.value)} placeholder="Имя" />
            <button className="btn" onClick={addTest}>
              Добавить
            </button>
          </div>
          <ul>
            {tests.map((t) => (
              <li key={t.id} className="row spaceBetween">
                <span>{t.name}</span>
                <button className="btn btn-danger" onClick={() => delTest(t.id)}>
                  Удалить
                </button>
              </li>
            ))}
          </ul>
        </div>
      </div>

      <div className="card">
        <h3>Активности</h3>
        {activities.length === 0 && <p className="muted">Пока нет активностей, открытых для этой комнаты.</p>}
        {activities.map((a) => (
          <div key={a.activity.id} className="activityRow">
            <div>
              <div className="listTitle">{a.activity.title}</div>
              <div className="muted">{a.activity_group?.title || "Без категории"}</div>
            </div>
            <div className="right">
              <span className={a.is_matched ? "badge badgeOk" : "badge"}>{a.is_matched ? "matched" : "pending"}</span>
              <span className="muted">
                {a.likes_count}/{a.members_count} · req {a.required_likes}
              </span>
            </div>
          </div>
        ))}
      </div>

      {status && <p className="muted">{status}</p>}
    </>
  );
}

