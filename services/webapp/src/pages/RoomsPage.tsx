import { useEffect, useState } from "react";
import type { ApiClient } from "../api/client";
import type { Room } from "../types";

export function RoomsPage({ api, token, onOpenRoom }: { api: ApiClient; token: string; onOpenRoom: (roomId: string) => void }) {
  const [rooms, setRooms] = useState<Room[]>([]);
  const [title, setTitle] = useState("Пара");
  const [type, setType] = useState<"pair" | "group">("pair");
  const [status, setStatus] = useState<string>("");

  const load = async () => {
    setStatus("");
    try {
      setRooms(await api.listRooms(token));
    } catch (e: any) {
      setStatus(e.message || "Ошибка");
    }
  };

  useEffect(() => {
    void load();
  }, []);

  const create = async () => {
    setStatus("");
    try {
      const r = await api.createRoom(token, title, type);
      setTitle("");
      await load();
      onOpenRoom(r.id);
    } catch (e: any) {
      setStatus(e.message || "Ошибка");
    }
  };

  return (
    <>
      <h2>Комнаты</h2>
      <div className="card">
        <div className="row">
          <input className="input" value={title} onChange={(e) => setTitle(e.target.value)} placeholder="Название" />
          <select className="input" value={type} onChange={(e) => setType(e.target.value as any)}>
            <option value="pair">pair</option>
            <option value="group">group</option>
          </select>
          <button className="btn btn-primary" onClick={create}>
            Создать
          </button>
        </div>
      </div>

      <div className="list">
        {rooms.map((r) => (
          <button key={r.id} className="listItem" onClick={() => onOpenRoom(r.id)}>
            <div className="listTitle">{r.title}</div>
            <div className="muted">
              {r.type} · max {r.max_members}
            </div>
          </button>
        ))}
      </div>

      {status && <p className="muted">{status}</p>}
    </>
  );
}

