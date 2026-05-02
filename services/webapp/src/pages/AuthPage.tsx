import { useState } from "react";
import type { ApiClient } from "../api/client";

export function AuthPage({
  api,
  telegramInitData,
  onAuth
}: {
  api: ApiClient;
  telegramInitData: string | null;
  onAuth: (token: string) => void;
}) {
  const [status, setStatus] = useState<string>("");
  const [name, setName] = useState("MVP User");

  const loginWebApp = async (initData: string) => {
    setStatus("Авторизация...");
    try {
      const res = await api.authTelegramWebApp(initData);
      onAuth(res.token);
    } catch (e: any) {
      setStatus(e.message || "Ошибка");
    }
  };

  const loginDev = async () => loginWebApp("dev");

  const loginManual = async () => {
    setStatus("Авторизация...");
    try {
      const res = await api.authTelegram(123456789, name);
      onAuth(res.token);
    } catch (e: any) {
      setStatus(e.message || "Ошибка");
    }
  };

  return (
    <>
      <h1>UsFlow</h1>
      <p className="muted">Telegram-first MVP. В dev режиме можно войти без реального initData.</p>

      {telegramInitData && (
        <button className="btn btn-primary" onClick={() => loginWebApp(telegramInitData)}>
          Войти через Telegram WebApp
        </button>
      )}

      <div className="card">
        <h3>Dev login</h3>
        <button className="btn" onClick={loginDev}>
          Войти как тестовый пользователь
        </button>
      </div>

      <div className="card">
        <h3>Manual login</h3>
        <p className="muted">Fallback для локальной отладки без Telegram.</p>
        <input className="input" value={name} onChange={(e) => setName(e.target.value)} placeholder="Name" />
        <button className="btn" onClick={loginManual}>
          Войти
        </button>
      </div>

      {status && <p className="muted">{status}</p>}
    </>
  );
}

