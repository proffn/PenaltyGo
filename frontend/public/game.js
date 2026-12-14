import { createPitch } from "./scene.js";

const $ = (id) => document.getElementById(id);
const icons = {
  user: '<circle cx="12" cy="8" r="3.5"/><path d="M5 21v-2a7 7 0 0 1 14 0v2"/>',
  arrow: '<path d="M4 12h15m-6-6 6 6-6 6"/>',
  back: '<path d="M20 12H5m6-6-6 6 6 6"/>',
  play: '<path d="m7 4 13 8-13 8z" fill="currentColor" stroke="none"/>',
  cup: '<path d="M7 3h10v6a5 5 0 0 1-10 0zM7 5H3v2a4 4 0 0 0 4 4m10-6h4v2a4 4 0 0 1-4 4m-5 4v5m-4 1h8"/>',
  pad: '<path d="M7 6h10q3 0 4 5l1 5q0 4-3 3l-4-3H9l-4 3q-3 1-3-3l1-5q1-5 4-5zM5 11h6m-3-3v6m8-3h.1m3 2h.1"/>',
  aim: '<circle cx="12" cy="12" r="7"/><path d="M12 2v5m0 10v5M2 12h5m10 0h5"/><circle cx="12" cy="12" r="1"/>',
  bolt: '<path d="M14 2 4 14h7l-1 8 10-13h-7z"/>',
  ball: '<circle cx="12" cy="12" r="9"/><path d="m12 8 4 3-1.5 4.5h-5L8 11zm0 0V3m4 8 4.5-2m-6 6.5 3 3.5m-8-3.5-3 3.5M8 11 3.5 9"/>',
  mute: '<path d="M3 9h4l5-4v14l-5-4H3zm13 1 5 5m0-5-5 5"/>',
  volume: '<path d="M3 9h4l5-4v14l-5-4H3zm13-1a6 6 0 0 1 0 8m3-11a10 10 0 0 1 0 14"/>',
};

function icon(name) {
  return '<svg class="icon" viewBox="0 0 24 24" aria-hidden="true">' + icons[name] + "</svg>";
}
document
  .querySelectorAll("[data-icon]")
  .forEach((el) => (el.innerHTML = icon(el.dataset.icon)));
const labels = {
  GOAL: "ГОЛ!",
  SAVE: "СЕЙВ!",
  MISS: "МИМО!",
  POST: "ШТАНГА!",
  CROSSBAR: "ПЕРЕКЛАДИНА!",
  UNKNOWN: "Исход не получен",
};
let pitch,
  game,
  player,
  results = [],
  busy = false,
  screen = "menu",
  previous = "menu",
  needsSync = false;
let audio,
  sound = false;

function tone(frequency, seconds) {
  if (!sound || !audio) return;
  const osc = audio.createOscillator(),
    gain = audio.createGain();
  osc.connect(gain);
  gain.connect(audio.destination);
  osc.frequency.value = frequency;
  gain.gain.setValueAtTime(0.055, audio.currentTime);
  gain.gain.exponentialRampToValueAtTime(0.001, audio.currentTime + seconds);
  osc.start();
  osc.stop(audio.currentTime + seconds);
}
$("sound").onclick = () => {
  sound = !sound;
  if (sound) {
    audio ??= new AudioContext();
    audio.resume();
    tone(480, 0.12);
  }
  $("sound").innerHTML = icon(sound ? "volume" : "mute");
  $("sound").title = sound ? "Выключить звук" : "Включить звук";
  $("sound").setAttribute("aria-label", $("sound").title);
};

function stored(key, fallback) {
  try {
    return JSON.parse(localStorage.getItem("pg." + key)) ?? fallback;
  } catch {
    return fallback;
  }
}

function save(key, value) {
  try {
    localStorage.setItem("pg." + key, JSON.stringify(value));
  } catch {}
}

function validId(id) {
  if (typeof id !== "string" && typeof id !== "number") return false;
  return /^[1-9]\d*$/.test(String(id)) && Number(id) <= 2147483647;
}

function forget(key) {
  try {
    localStorage.removeItem("pg." + key);
  } catch {}
}

function seriesKey(playerId) {
  return "series." + playerId;
}

function migrateSeries() {
  const legacy = stored("series", null);
  if (!validId(legacy?.id) || !validId(legacy?.playerId)) return;
  const key = seriesKey(legacy.playerId);
  if (!validId(stored(key, null)?.id)) save(key, legacy);
  if (validId(stored(key, null)?.id)) forget("series");
}

function historyFor(state, saved, known = []) {
  const savedResults =
    String(saved?.id) === String(state.id) && Array.isArray(saved?.results)
      ? saved.results
      : [];
  return Array.from({ length: Number(state.shots) }, (_, index) => {
    for (const result of [known[index], savedResults[index]]) {
      if (typeof result === "string" && Object.hasOwn(labels, result) && result !== "UNKNOWN")
        return result;
    }
    return "UNKNOWN";
  });
}

const finalResultKey = "pg.finalShot";
let sharedFinalShot;

function acceptGame(state, shot, recoveredGoal = false) {
  const key = seriesKey(player.id);
  const saved = stored(key, null);
  const sameGame = game && String(game.id) === String(state.id);
  results = historyFor(state, saved, sameGame ? results : []);
  game = state;
  const last = Number(game.shots) - 1;
  if (shot) results[last] = shot.result;
  else if (recoveredGoal) results[last] = "GOAL";
  else if (sharedFinalShot?.id === game.id && sharedFinalShot.playerId === game.playerId) {
    results[last] = sharedFinalShot.result;
  }
  if (game.status === "FINISHED") {
    if (String(saved?.id) === String(game.id)) {
      if (shot || recoveredGoal) {
        save("finalShot", { id: game.id, playerId: game.playerId, result: results[last] });
        forget("finalShot");
      }
      forget(key);
    }
    return;
  }
  if (String(saved?.id) !== String(game.id)) return;
  const count = Array.isArray(saved.results) ? saved.results.length : 0;
  if (count <= results.length || count > 5) save(key, { id: game.id, results });
}

async function openSeries(fresh) {
  game = null;
  results = [];
  needsSync = false;
  const key = seriesKey(player.id);
  const saved = stored(key, null);
  if (!fresh && validId(saved?.id)) {
    try {
      const { game: state } = await request("/games/" + saved.id);
      if (String(state.playerId) === String(player.id) && state.status === "ACTIVE") {
        acceptGame(state);
        return;
      }
    } catch (error) {
      if (error.status !== 404) throw error;
    }
  }
  const { id } = await request("/games", { playerId: player.id });
  save(key, { id, results: [] });
  const response = await request("/games/" + id);
  acceptGame(response.game);
}

function alertUser(message = "") {
  $("notice").textContent = message;
  $("notice").hidden = !message;
}

function connection(ok) {
  $("connection").classList.toggle("online", ok);
  $("connection").lastElementChild.textContent = ok ? "Сервер в сети" : "Нет связи";
}

async function request(path, data) {
  let response;
  try {
    response = await fetch("/api" + path, {
      method: data ? "POST" : "GET",
      headers: data ? { "Content-Type": "application/json" } : {},
      body: data ? JSON.stringify(data) : undefined,
      cache: "no-store",
      signal: AbortSignal.timeout(15000),
    });
  } catch {
    connection(false);
    throw new Error("Нет ответа от сервера. Проверьте соединение и повторите попытку.");
  }
  connection(response.status < 500);
  if (!response.ok) {
    const body = await response.json().catch(() => ({}));
    const err = new Error(
      response.status >= 500
        ? "Игровой сервер временно недоступен."
        : body.message || "Запрос не выполнен.",
    );
    err.status = response.status;
    throw err;
  }
  return response.json();
}
let refreshPending = false;

function lock(value) {
  busy = value;
  document
    .querySelectorAll(
      "#start button,#name,#again,[data-board],[data-menu],#power,#sync,#back,#refresh",
    )
    .forEach((el) => (el.disabled = value));
  pitch?.enable(screen === "hud" && !value && !needsSync);
  if (!value && refreshPending) {
    refreshPending = false;
    queueMicrotask(refreshSeries);
  }
}

function show(next) {
  screen = next;
  alertUser();
  for (const id of ["menu", "hud", "board", "finish"]) $(id).hidden = id !== next;
  $("arena").className = "arena " + (next === "hud" ? "playing" : next);
  if (next === "hud") pitch.show();
  else pitch?.hide();
  lock(busy);
}

function updateHUD() {
  $("player").textContent = player.name;
  $("player").title = player.name;
  $("round").textContent = "Удар " + Math.min(Number(game.shots) + 1, 5) + " из 5";
  $("goals").textContent = "Голы: " + game.goals;
  $("dots").replaceChildren();
  for (let i = 0; i < 5; i++) {
    const dot = document.createElement("span");
    const result = results[i];
    dot.className = "dot";
    if (result === "GOAL") dot.classList.add("good");
    else if (result === "UNKNOWN") dot.classList.add("unknown");
    else if (result) dot.classList.add("bad");
    dot.title = "Удар " + (i + 1) + " · " + (labels[result] || "Впереди");
    $("dots").append(dot);
  }
  $("sync").hidden = !needsSync;
}

function finish() {
  $("finalName").textContent = player.name;
  $("finalGoals").textContent = game.goals;
  $("conversion").textContent =
    "Реализация — " + Math.round((Number(game.goals) / 5) * 100) + "%";
  $("history").replaceChildren();
  results.forEach((v, i) => {
    const el = document.createElement("span");
    el.textContent = i + 1 + " · " + labels[v];
    $("history").append(el);
  });
  show("finish");
}

async function getPlayer(name) {
  const list = stored("players", []);
  const known = Array.isArray(list)
    ? list.filter((p) => validId(p?.id) && typeof p.name === "string")
    : [];
  const saved = known.find((p) => p.name === name);
  if (saved) {
    try {
      const res = await request("/players/" + saved.id);
      if (res.player.name === name) return res.player;
    } catch (e) {
      if (e.status !== 404) throw e;
    }
  }
  const { id } = await request("/players", { name });
  const p = { id, name };
  save("players", [...known.filter((v) => v.name !== name), p]);
  return p;
}

async function start(fresh = false) {
  if (busy) return;
  const name = $("name").value.trim();
  if (!name || [...name].length > 50) {
    alertUser("Введите имя длиной от 1 до 50 символов.");
    return;
  }
  lock(true);
  alertUser();
  try {
    if (!pitch) {
      try {
        pitch = createPitch($("world"), shoot);
      } catch {
        throw new Error("Для игры нужен WebGL. Включите аппаратное ускорение в браузере.");
      }
    }
    if (!fresh || player?.name !== name) player = await getPlayer(name);
    save("lastName", name);
    await openSeries(fresh);
    $("feedback").textContent = "";
    show("hud");
    updateHUD();
  } catch (e) {
    alertUser(e.message);
  } finally {
    lock(false);
  }
}

async function sync() {
  const previousGame = game;
  const { game: state } = await request("/games/" + previousGame.id);
  const addedShots = Number(state.shots) - Number(previousGame.shots);
  const addedGoals = Number(state.goals) - Number(previousGame.goals);
  const recoveredGoal = needsSync && addedShots === 1 && addedGoals === 1;
  acceptGame(state, null, recoveredGoal);
  needsSync = false;
  updateHUD();
  if (game.status === "FINISHED") finish();
  return addedShots;
}

async function shoot(x, y) {
  if (busy || needsSync || screen !== "hud" || game.status !== "ACTIVE") return;
  lock(true);
  alertUser();
  $("feedback").textContent = "Удар…";
  try {
    const { game: updated, shot } = await request("/games/" + game.id + "/shots", {
      targetX: x,
      targetY: y,
      power: Number($("power").value),
    });
    acceptGame(updated, shot);
    await pitch.shoot(shot, () => {
      tone(shot.isGoal ? 690 : 210, 0.22);
      $("feedback").textContent = labels[shot.result];
      updateHUD();
    });
    if (game.status === "FINISHED") finish();
  } catch {
    $("feedback").textContent = "";
    needsSync = true;
    try {
      const addedShots = await sync();
      if (addedShots > 0) {
        $("feedback").textContent = labels[results.at(-1)];
        if (game.status === "ACTIVE") alertUser("Удар учтён. Счёт обновлён.");
      } else if (game.status === "ACTIVE") {
        alertUser("Сервер пока не учёл удар. Счёт сверён.");
      }
    } catch {
      alertUser("Не удалось сверить счёт. Проверьте соединение и обновите состояние.");
      updateHUD();
    }
  } finally {
    lock(false);
  }
}

async function board() {
  if (busy) return;
  if (screen !== "board") previous = screen;
  show("board");
  lock(true);
  $("rows").replaceChildren();
  $("boardStatus").textContent = "Загрузка…";
  try {
    const { players = [] } = await request("/leaderboard");
    for (const [i, p] of players.entries()) {
      const tr = document.createElement("tr");
      for (const value of [i + 1, p.name, p.gamesPlayed, p.goals, p.bestScore]) {
        const td = document.createElement("td");
        td.textContent = value;
        tr.append(td);
      }
      $("rows").append(tr);
    }
    $("boardStatus").textContent = players.length
      ? "Результаты обновляются после обработки серии."
      : "Пока нет завершённых серий.";
  } catch (e) {
    $("boardStatus").textContent = e.message;
  } finally {
    lock(false);
  }
}
$("start").onsubmit = (e) => {
  e.preventDefault();
  start();
};
$("again").onclick = () => start(true);
$("power").oninput = () => ($("strength").textContent = $("power").value + "%");

$("back").onclick = () => show(previous);
$("refresh").onclick = board;
document.querySelectorAll("[data-board]").forEach((b) => (b.onclick = board));
document.querySelectorAll("[data-menu],.brand").forEach(
  (b) =>
    (b.onclick = (e) => {
      e.preventDefault();
      if (!busy) show("menu");
    }),
);

async function refreshSeries() {
  if (screen !== "hud") return;
  if (busy) {
    refreshPending = true;
    return;
  }
  lock(true);
  try {
    const waitingForShot = needsSync;
    const addedShots = await sync();
    if (waitingForShot && addedShots > 0) $("feedback").textContent = labels[results.at(-1)];
    alertUser();
  } catch (error) {
    needsSync = true;
    updateHUD();
    alertUser(error.message);
  } finally {
    lock(false);
  }
}
$("sync").onclick = refreshSeries;
window.addEventListener("storage", (event) => {
  if (event.key === finalResultKey && event.newValue && game) {
    try {
      const message = JSON.parse(event.newValue);
      if (message.id === game.id && message.playerId === game.playerId &&
          typeof message.result === "string" && Object.hasOwn(labels, message.result)) {
        sharedFinalShot = message;
        if (screen === "finish") {
          results[Number(game.shots) - 1] = message.result;
          finish();
        }
      }
    } catch {}
  }
  if (player && event.key === "pg." + seriesKey(player.id)) {
    const saved = stored(seriesKey(player.id), null);
    if (
      !saved ||
      String(saved.id) !== String(game?.id) ||
      saved.results?.length !== Number(game?.shots)
    )
      refreshSeries();
  }
});
document.addEventListener("visibilitychange", () => {
  if (document.visibilityState === "visible") refreshSeries();
});
migrateSeries();
const lastName = stored("lastName", "");
$("name").value = typeof lastName === "string" ? lastName : "";
request("/leaderboard").catch(() => {});
