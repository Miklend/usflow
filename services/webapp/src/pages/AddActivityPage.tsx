import { useEffect, useState } from "react";
import type { ApiClient } from "../api/client";
import type { ActivityGroup, Room } from "../types";

export function AddActivityPage({ api, token, onCreated }: { api: ApiClient; token: string; onCreated: (roomId: string) => void }) {
  const [title, setTitle] = useState("Посмотреть Интерстеллар");
  const [description, setDescription] = useState("");
  const [groups, setGroups] = useState<ActivityGroup[]>([]);
  const [rooms, setRooms] = useState<Room[]>([]);
  const [groupId, setGroupId] = useState<string>("");
  const [selectedRooms, setSelectedRooms] = useState<Record<string, boolean>>({});
  const [status, setStatus] = useState("");

  useEffect(() => {
    (async () => {
      try {
        const [gs, rs] = await Promise.all([api.listActivityGroups(token), api.listRooms(token)]);
        setGroups(gs);
        setRooms(rs);
        setGroupId(gs[0]?.id || "");
      } catch (e: any) {
        setStatus(e.message || "Ошибка");
      }
    })();
  }, []);

  const toggleRoom = (id: string) => setSelectedRooms((s) => ({ ...s, [id]: !s[id] }));

  const create = async () => {
    setStatus("");
    try {
      const room_ids = Object.keys(selectedRooms).filter((id) => selectedRooms[id]);
      const payload: any = { title, description, room_ids };
      if (groupId) payload.activity_group_id = groupId;
      await api.createActivity(token, payload);
      if (room_ids[0]) onCreated(room_ids[0]);
      else setStatus("Активность создана. Открой комнату, чтобы увидеть ее.");
    } catch (e: any) {
      setStatus(e.message || "Ошибка");
    }
  };

  return (
    <>
      <h2>Добавить активность</h2>
      <div className="card">
        <label className="label">Title</label>
        <input className="input" value={title} onChange={(e) => setTitle(e.target.value)} />
        <label className="label">Description</label>
        <textarea className="input" value={description} onChange={(e) => setDescription(e.target.value)} rows={3} />
        <label className="label">Group</label>
        <select className="input" value={groupId} onChange={(e) => setGroupId(e.target.value)}>
          {groups.map((g) => (
            <option key={g.id} value={g.id}>
              {g.title}
            </option>
          ))}
        </select>
        <label className="label">Rooms visibility</label>
        <div className="chips">
          {rooms.map((r) => (
            <button key={r.id} className={`chip ${selectedRooms[r.id] ? "chipOn" : ""}`} onClick={() => toggleRoom(r.id)}>
              {r.title}
            </button>
          ))}
        </div>
        <button className="btn btn-primary" onClick={create}>
          Создать
        </button>
      </div>
      {status && <p className="muted">{status}</p>}
    </>
  );
}

