import { useEffect, useMemo, useState } from "react";
import { ApiClient } from "./api/client";
import { AuthPage } from "./pages/AuthPage";
import { RoomsPage } from "./pages/RoomsPage";
import { RoomPage } from "./pages/RoomPage";
import { ActivityGroupsPage } from "./pages/ActivityGroupsPage";
import { AddActivityPage } from "./pages/AddActivityPage";
import { VotingPage } from "./pages/VotingPage";
import { MatchesPage } from "./pages/MatchesPage";

type Route =
  | { name: "auth" }
  | { name: "rooms" }
  | { name: "room"; roomId: string }
  | { name: "groups" }
  | { name: "add_activity" }
  | { name: "voting"; roomId: string }
  | { name: "matches"; roomId: string };

function getTelegramInitData(): string | null {
  const anyWin = window as any;
  const initData = anyWin?.Telegram?.WebApp?.initData;
  return typeof initData === "string" && initData.length > 0 ? initData : null;
}

export default function App() {
  const apiBaseUrl = import.meta.env.VITE_API_BASE_URL || "http://localhost:8080";
  const api = useMemo(() => new ApiClient(apiBaseUrl), [apiBaseUrl]);

  const [token, setToken] = useState<string | null>(() => localStorage.getItem("usflow_token"));
  const [route, setRoute] = useState<Route>(() => (token ? { name: "rooms" } : { name: "auth" }));

  useEffect(() => {
    if (token) localStorage.setItem("usflow_token", token);
    else localStorage.removeItem("usflow_token");
  }, [token]);

  const logout = () => {
    setToken(null);
    setRoute({ name: "auth" });
  };

  if (!token) {
    return (
      <div className="container">
        <AuthPage
          api={api}
          telegramInitData={getTelegramInitData()}
          onAuth={(t) => {
            setToken(t);
            setRoute({ name: "rooms" });
          }}
        />
      </div>
    );
  }

  return (
    <div className="container">
      <header className="header">
        <div className="brand" onClick={() => setRoute({ name: "rooms" })} role="button" tabIndex={0}>
          UsFlow
        </div>
        <nav className="nav">
          <button className="btn" onClick={() => setRoute({ name: "rooms" })}>Комнаты</button>
          <button className="btn" onClick={() => setRoute({ name: "groups" })}>Группы</button>
          <button className="btn" onClick={() => setRoute({ name: "add_activity" })}>Добавить</button>
          <button className="btn btn-danger" onClick={logout}>Выйти</button>
        </nav>
      </header>

      {route.name === "rooms" && <RoomsPage api={api} token={token} onOpenRoom={(roomId) => setRoute({ name: "room", roomId })} />}
      {route.name === "room" && (
        <RoomPage
          api={api}
          token={token}
          roomId={route.roomId}
          onBack={() => setRoute({ name: "rooms" })}
          onVoting={() => setRoute({ name: "voting", roomId: route.roomId })}
          onMatches={() => setRoute({ name: "matches", roomId: route.roomId })}
        />
      )}
      {route.name === "groups" && <ActivityGroupsPage api={api} token={token} />}
      {route.name === "add_activity" && <AddActivityPage api={api} token={token} onCreated={(roomId) => setRoute({ name: "room", roomId })} />}
      {route.name === "voting" && <VotingPage api={api} token={token} roomId={route.roomId} onBack={() => setRoute({ name: "room", roomId: route.roomId })} />}
      {route.name === "matches" && <MatchesPage api={api} token={token} roomId={route.roomId} onBack={() => setRoute({ name: "room", roomId: route.roomId })} />}
    </div>
  );
}

