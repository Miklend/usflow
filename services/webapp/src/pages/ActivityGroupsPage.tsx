import { useEffect, useState } from "react";
import type { ApiClient } from "../api/client";
import type { ActivityGroup } from "../types";

export function ActivityGroupsPage({ api, token }: { api: ApiClient; token: string }) {
  const [items, setItems] = useState<ActivityGroup[]>([]);
  const [title, setTitle] = useState("Кино");
  const [status, setStatus] = useState("");

  const load = async () => {
    setStatus("");
    try {
      setItems(await api.listActivityGroups(token));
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
      await api.createActivityGroup(token, title);
      setTitle("");
      await load();
    } catch (e: any) {
      setStatus(e.message || "Ошибка");
    }
  };

  const rename = async (g: ActivityGroup) => {
    const next = prompt("Новое имя", g.title);
    if (!next) return;
    setStatus("");
    try {
      await api.updateActivityGroup(token, g.id, next);
      await load();
    } catch (e: any) {
      setStatus(e.message || "Ошибка");
    }
  };

  const del = async (g: ActivityGroup) => {
    if (!confirm(`Удалить группу "${g.title}"?`)) return;
    setStatus("");
    try {
      await api.deleteActivityGroup(token, g.id);
      await load();
    } catch (e: any) {
      setStatus(e.message || "Ошибка");
    }
  };

  return (
    <>
      <h2>Группы активностей</h2>
      <div className="card">
        <div className="row">
          <input className="input" value={title} onChange={(e) => setTitle(e.target.value)} placeholder="Название" />
          <button className="btn btn-primary" onClick={create}>
            Создать
          </button>
        </div>
      </div>

      <div className="list">
        {items.map((g) => (
          <div key={g.id} className="listRow">
            <div>
              <div className="listTitle">{g.title}</div>
            </div>
            <div className="row">
              <button className="btn" onClick={() => rename(g)}>
                Редактировать
              </button>
              <button className="btn btn-danger" onClick={() => del(g)}>
                Удалить
              </button>
            </div>
          </div>
        ))}
      </div>

      {status && <p className="muted">{status}</p>}
    </>
  );
}

