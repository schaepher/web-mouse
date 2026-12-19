(() => {
  "use strict";

  const $ = (id) => document.getElementById(id);
  const pad = $("pad");
  const dot = $("cursorDot");
  const connectLayer = $("connectLayer");
  const connectBtn = $("connectBtn");
  const connectLabel = connectBtn.querySelector(".connect-label");
  const connectStatus = $("connectStatus");
  const hud = $("hud");
  const hudText = $("hudText");
  const clickToggle = $("clickToggle");
  const keepAwakeToggle = $("keepAwakeToggle");
  const wakeVideo = $("wakeVideo");
  const fsBtn = $("fsBtn");
  const disconnectBtn = $("disconnectBtn");
  const screenLabel = $("screenLabel");
  const specScreen = $("specScreen");
  const specTransport = $("specTransport");
  const toast = $("toast");
  const rightClickBtn = $("rightClickBtn");
  const rightClickLabel = rightClickBtn.querySelector("span:last-child");
  const keyboardBtn = $("keyboardBtn");
  const keyboardStatus = $("keyboardStatus");
  const keyboardStateChip = $("keyboardStateChip");
  const touchpadStateChip = $("touchpadStateChip");
  const keySink = $("keySink");
  const configLayer = $("configLayer");
  const configBtn = $("configBtn");
  const configCloseBtn = $("configCloseBtn");
  const touchpadOptionsRow = $("touchpadOptionsRow");
  const osk = $("osk");
  const oskKeys = $("oskKeys");
  const oskCloseBtn = $("oskCloseBtn");
  const oskBtn = $("oskBtn");
  const backButton = $("backButton");
  const forwardButton = $("forwardButton");
  const touchpadBtn = $("touchpadBtn");
  const wheelDirBtn = $("wheelDirBtn");
  const touchpadSpeedBtn = $("touchpadSpeedBtn");
  const mouseMonitorTrack = $("mouseMonitorTrack");
  const scrollStripLeft = $("scrollStripLeft");
  const scrollStripRight = $("scrollStripRight");
  const scrollStrips = [scrollStripLeft, scrollStripRight];
  const reconnectLayer = $("reconnectLayer");
  const reconnectTitle = $("reconnectTitle");
  const reconnectMessage = $("reconnectMessage");
  const reconnectKeyboard = $("reconnectKeyboard");
  const reconnectCountdown = $("reconnectCountdown");
  const reconnectNowBtn = $("reconnectNowBtn");
  const reconnectCancelBtn = $("reconnectCancelBtn");

  const storageKey = "openmouth.clickSync";
  const keepAwakeStorageKey = "openmouth.keepAwake";
  const touchpadStorageKey = "openmouth.touchpad";
  const touchpadDirectionKey = "openmouth.touchpadNatural";
  const touchpadSpeedKey = "openmouth.touchpadSpeed";
  const TOUCHPAD_SPEEDS = [3.5, 4, 4.5, 5, 5.5, 6, 6.5, 7, 7.5, 8];
  const DEFAULT_TOUCHPAD_SPEED = 7;
  const TOUCHPAD_DOUBLE_TAP_MS = 1000;
  const TOUCHPAD_TAP_MS = 300;
  const TOUCHPAD_DRAG_HOLD_MS = 400;
  // The second press may land anywhere on the pad. Allow generous finger
  // movement while it is held so a real touch does not cancel the drag.
  const TOUCHPAD_DRAG_SLOP = 40;

  function readTouchpadSpeed() {
    try {
      const value = Number(localStorage.getItem(touchpadSpeedKey));
      if (TOUCHPAD_SPEEDS.includes(value)) return value;
    } catch (_) {
      /* localStorage can be unavailable in private mode. */
    }
    return DEFAULT_TOUCHPAD_SPEED;
  }

  const state = {
    ws: null,
    connected: false,
    connecting: false,
    intentionalClose: false,
    hadConnected: false,
    connectError: "",
    pending: null,
    raf: 0,
    relative: { dx: 0, dy: 0, raf: 0 },
    rect: pad.getBoundingClientRect(),
    lastPoint: { x: 0.5, y: 0.5 },
    lastPointerType: "mouse",
    lastRightButtonAt: 0,
    rightClickTimer: 0,
    activePointers: new Map(),
    sideButtons: new Map(),
    sideTimers: new Map(),
    sideFlashTimers: new Map(),
    sideHandledAt: new Map(),
    mouseLog: [],
    touchpadMode: readBool(touchpadStorageKey, false),
    touchpadNatural: readBool(touchpadDirectionKey, true),
    touchpadSpeed: readTouchpadSpeed(),
    oskMods: new Set(),
    oskCaps: false,
    oskTouches: new Map(),
    oskTouchStartAt: 0,
    oskTouchMax: 0,
    oskMultiStartAt: 0,
    oskMultiArmed: false,
    oskMultiMoved: false,
    oskSuppressClicks: false,
    oskSuppressTimer: 0,
    touchpadGesture: {
      touches: new Map(),
      maxTouches: 0,
      startAt: 0,
      startX: 0,
      startY: 0,
      singleMoved: false,
      moveDx: 0,
      moveDy: 0,
      threeStartAt: 0,
      threeStartX: 0,
      threeStartY: 0,
      threeArmed: false,
      threeMoved: false,
      fourStartAt: 0,
      fourStartX: 0,
      fourStartY: 0,
      fourArmed: false,
      fourMoved: false,
      twoStartAt: 0,
      twoStartX: 0,
      twoStartY: 0,
      lastAverageX: 0,
      lastAverageY: 0,
      scrollAxis: null,
      twoMoved: false,
      scrolled: false,
      scrollAccum: 0,
      dragging: false,
      secondTap: false,
      dragArmed: false,
      dragTimer: 0,
    },
    // Non-touchpad touch input is deferred until movement or release so a
    // three/four-finger tap can open the keyboard without first clicking.
    touchMouseGesture: {
      touches: new Map(),
      maxTouches: 0,
      startedAt: 0,
      tapAt: 0,
      tapArmed: false,
      moved: false,
    },
    clickSync: readBool(storageKey, true),
    lastTouchpadTapAt: 0,
    stripPointerId: null,
    stripElement: null,
    stripLastY: 0,
    stripAccum: 0,
    heartbeat: 0,
    lastPong: 0,
    keepAwake: readBool(keepAwakeStorageKey, true),
    wakeLock: null,
    wakeGeneration: 0,
    wakeRequest: null,
    wakeRequestGeneration: 0,
    wakeVideoOwner: null,
    wakeVideoActive: false,
    wakeGestureRetry: false,
    wakeWarned: false,
    toastTimer: 0,
    helloTimer: 0,
    hostScreen: null,
    inputAvailable: true,
    inputReason: "",
    inputWarned: false,
    keyboardActive: false,
    keyboardDesired: false,
    autoReconnect: false,
    reconnectAttempt: 0,
    reconnectTimer: 0,
    reconnectCountdownTimer: 0,
    reconnectDeadline: 0,
  };

  function readBool(key, fallback) {
    try {
      const raw = localStorage.getItem(key);
      return raw === null ? fallback : raw === "1";
    } catch (_) {
      return fallback;
    }
  }

  function writeBool(key, value) {
    try {
      localStorage.setItem(key, value ? "1" : "0");
    } catch (_) {
      /* localStorage can be unavailable in private mode. */
    }
  }

  function writeNumber(key, value) {
    try {
      localStorage.setItem(key, String(value));
    } catch (_) {
      /* localStorage can be unavailable in private mode. */
    }
  }

  function clamp(value, min, max) {
    return Math.min(max, Math.max(min, value));
  }

  function round4(value) {
    return Math.round(value * 10000) / 10000;
  }

  function setStatus(message, kind = "") {
    connectStatus.textContent = message || "";
    connectStatus.classList.toggle("is-error", kind === "error");
    connectStatus.classList.toggle("is-ok", kind === "ok");
  }

  function showToast(message, kind = "", duration = 2200) {
    window.clearTimeout(state.toastTimer);
    toast.textContent = message;
    toast.classList.toggle("is-error", kind === "error");
    toast.classList.add("is-visible");
    state.toastTimer = window.setTimeout(() => {
      toast.classList.remove("is-visible");
    }, duration);
  }

  function applyHostScreen(screen) {
    if (!screen || !Number.isFinite(screen.width) || !Number.isFinite(screen.height)) {
      return;
    }
    state.hostScreen = screen;
    const text = `${screen.width} × ${screen.height}`;
    screenLabel.textContent = `PC · ${text}`;
    specScreen.textContent = text;
    screenLabel.title = `虚拟桌面原点 (${screen.left}, ${screen.top})`;
  }

  function applyInputStatus(input) {
    if (!input || typeof input !== "object") return;
    state.inputAvailable = input.available !== false;
    state.inputReason = input.reason || "";
    const pill = document.querySelector(".hud-pill");
    pill?.classList.toggle("is-error", !state.inputAvailable);

    if (!state.inputAvailable) {
      hudText.textContent = "已连接 · 无鼠标权限";
      hudText.title =
        state.inputReason ||
        "服务端当前 Windows 会话不允许注入鼠标输入。请查看电脑端终端日志。";
      if (!state.inputWarned) {
        state.inputWarned = true;
        setStatus(
          "服务器无法控制鼠标。请把 OpenMouth 启动在你要控制的 Windows 桌面会话中。",
          "error"
        );
        showToast("当前 Windows 会话不允许鼠标注入，请查看电脑端日志", "error", 6000);
      }
    } else {
      hudText.textContent = state.hostScreen
        ? `已连接 · ${state.hostScreen.width}×${state.hostScreen.height}`
        : "已连接";
      hudText.title = "移动鼠标即可控制 Windows 光标";
      state.inputWarned = false;
    }
  }

  async function loadInfo() {
    try {
      const response = await fetch("/api/info", { cache: "no-store" });
      if (!response.ok) throw new Error(`HTTP ${response.status}`);
      const info = await response.json();
      applyHostScreen(info.screen);
      applyInputStatus(info.input);
      if (info.clients > 0) {
        specTransport.textContent = `WebSocket · ${info.clients} 在线`;
      }
    } catch (_) {
      screenLabel.textContent = "主机信息不可用";
      specScreen.textContent = "—";
      setStatus("无法读取主机信息，请确认页面是从服务器打开的。", "error");
    }
  }

  function refreshRect() {
    state.rect = pad.getBoundingClientRect();
  }

  function syncConsoleLayout() {
    const top = hud.hidden ? 0 : Math.ceil(hud.getBoundingClientRect().height);
    const bottom = osk.hidden ? 0 : Math.ceil(osk.getBoundingClientRect().height);
    document.documentElement.style.setProperty("--console-top", `${top}px`);
    document.documentElement.style.setProperty("--console-bottom", `${bottom}px`);
    refreshRect();
  }

  function pointFromEvent(event) {
    const rect = state.rect;
    const width = Math.max(1, rect.width - 1);
    const height = Math.max(1, rect.height - 1);
    return {
      x: clamp((event.clientX - rect.left) / width, 0, 1),
      y: clamp((event.clientY - rect.top) / height, 0, 1),
    };
  }

  function moveDot(clientX, clientY) {
    dot.style.transform = `translate3d(${clientX}px, ${clientY}px, 0)`;
  }

  function showDot() {
    dot.classList.add("is-visible");
  }

  function hideDot() {
    dot.classList.remove("is-visible");
  }

  function setButtonBusy(busy, label) {
    connectBtn.disabled = busy;
    if (label) connectLabel.textContent = label;
  }

  function send(message, force = false) {
    const ws = state.ws;
    if (!ws || ws.readyState !== WebSocket.OPEN) return false;
    if (!force && ws.bufferedAmount > 64 * 1024) return false;
    ws.send(JSON.stringify(message));
    return true;
  }

  function queueMove(point) {
    state.pending = point;
    if (state.raf) return;
    state.raf = requestAnimationFrame(flushMove);
  }

  function flushMove() {
    state.raf = 0;
    const point = state.pending;
    state.pending = null;
    if (!point || !state.connected) return;
    send({ type: "move", x: round4(point.x), y: round4(point.y) });
  }

  function flushRelative() {
    state.relative.raf = 0;
    const dx = Math.trunc(state.relative.dx);
    const dy = Math.trunc(state.relative.dy);
    state.relative.dx -= dx;
    state.relative.dy -= dy;
    if (!state.connected || (dx === 0 && dy === 0)) return;
    send({ type: "move_rel", dx, dy }, true);
  }

  function queueRelative(dx, dy) {
    if (!state.connected) return;
    state.relative.dx += dx * state.touchpadSpeed;
    state.relative.dy += dy * state.touchpadSpeed;
    if (state.relative.raf) return;
    state.relative.raf = requestAnimationFrame(flushRelative);
  }

  function sendButtonAtCursor(button, action) {
    state.pending = null;
    send({ type: "button", button, action }, true);
  }

  function sendButton(point, button, action) {
    state.pending = null;
    send(
      {
        type: "button",
        x: round4(point.x),
        y: round4(point.y),
        button,
        action,
      },
      true
    );
  }

  function isSideButton(button) {
    return button === 3 || button === 4;
  }

  function renderMouseMonitor() {
    if (!mouseMonitorTrack) return;
    mouseMonitorTrack.replaceChildren();
    if (state.mouseLog.length === 0) {
      const empty = document.createElement("span");
      empty.className = "mouse-monitor-empty";
      empty.textContent = "点击鼠标按键查看原始事件…";
      mouseMonitorTrack.appendChild(empty);
      return;
    }
    for (const entry of state.mouseLog) {
      const chip = document.createElement("span");
      chip.className = "mouse-event";
      if (entry.side) chip.classList.add("is-side");
      if (entry.send) chip.classList.add("is-send");
      chip.textContent = entry.text;
      mouseMonitorTrack.appendChild(chip);
    }
    mouseMonitorTrack.scrollLeft = mouseMonitorTrack.scrollWidth;
  }

  function addMouseEvent(text, { side = false, send = false } = {}) {
    state.mouseLog.push({ text, side, send });
    if (state.mouseLog.length > 12) state.mouseLog.shift();
    renderMouseMonitor();
  }

  function resetMouseMonitor() {
    state.mouseLog = [];
    renderMouseMonitor();
  }

  function onMouseCapture(event) {
    if (!state.connected) return;
    if (event.type.startsWith("pointer") && event.pointerType && event.pointerType !== "mouse") {
      return;
    }
    let text;
    if (event.type === "wheel") {
      text = `wheel dx=${Math.round(event.deltaX)} dy=${Math.round(event.deltaY)}`;
    } else {
      const button = Number.isFinite(event.button) ? event.button : -1;
      const buttons = Number.isFinite(event.buttons) ? event.buttons : 0;
      text = `${event.type} button=${button} buttons=${buttons}`;
    }
    addMouseEvent(text, { side: isSideButton(event.button) });
  }

  function sideButtonElement(button) {
    if (button === 3) return backButton;
    if (button === 4) return forwardButton;
    return null;
  }

  function setSidePressedVisual(button, pressed) {
    const element = sideButtonElement(button);
    if (!element) return;
    element.classList.toggle("is-active", pressed);
    element.setAttribute("aria-pressed", pressed ? "true" : "false");
  }

  function flashSideButton(button) {
    const element = sideButtonElement(button);
    if (!element) return;
    const existing = state.sideFlashTimers.get(button);
    if (existing) window.clearTimeout(existing);
    element.classList.add("is-fired");
    state.sideFlashTimers.set(
      button,
      window.setTimeout(() => {
        element.classList.remove("is-fired");
        state.sideFlashTimers.delete(button);
      }, 180)
    );
  }

  function fireSideButton(button) {
    if (!state.connected) return;
    sendButtonAtCursor(button, "down");
    sendButtonAtCursor(button, "up");
    addMouseEvent(`send ${button === 3 ? "X1" : "X2"}`, { side: true, send: true });
    flashSideButton(button);
  }

  function releaseSideButton(button, point = state.lastPoint) {
    if (!state.sideButtons.has(button)) return false;
    state.sideButtons.delete(button);
    setSidePressedVisual(button, false);
    const timer = state.sideTimers.get(button);
    if (timer) {
      window.clearTimeout(timer);
      state.sideTimers.delete(button);
    }
    state.sideHandledAt.set(button, performance.now());
    sendButton(point, button, "up");
    return true;
  }

  function releaseAllSideButtons(point = state.lastPoint) {
    for (const button of [...state.sideButtons.keys()]) {
      releaseSideButton(button, point);
    }
    for (const timer of state.sideTimers.values()) {
      window.clearTimeout(timer);
    }
    state.sideTimers.clear();
  }

  function beginSideButton(event) {
    if (!state.connected || !isSideButton(event.button)) return;
    event.preventDefault();
    state.lastPointerType = "mouse";
    const point = pointFromEvent(event);
    state.lastPoint = point;
    moveDot(event.clientX, event.clientY);
    showDot();
    if (!state.clickSync || state.sideButtons.has(event.button)) return;

    state.sideButtons.set(event.button, point);
    sendButton(point, event.button, "down");
    setSidePressedVisual(event.button, true);
    try {
      if (event.pointerId !== undefined) {
        pad.setPointerCapture(event.pointerId);
      }
    } catch (_) {
      /* ignore */
    }
    const button = event.button;
    const existing = state.sideTimers.get(button);
    if (existing) window.clearTimeout(existing);
    state.sideTimers.set(
      button,
      window.setTimeout(() => {
        state.sideTimers.delete(button);
        releaseSideButton(button, state.lastPoint);
      }, 2000)
    );
  }

  function endSideButton(event) {
    if (!isSideButton(event.button) || !state.sideButtons.has(event.button)) {
      return false;
    }
    event.preventDefault();
    const hasCoordinates =
      Number.isFinite(event.clientX) && Number.isFinite(event.clientY);
    const point = hasCoordinates ? pointFromEvent(event) : state.lastPoint;
    if (hasCoordinates) {
      state.lastPoint = point;
      moveDot(event.clientX, event.clientY);
      showDot();
    }
    releaseSideButton(event.button, point);
    return true;
  }

  function sendHello() {
    if (!state.connected) return;
    send({
      type: "hello",
      viewport: {
        width: window.innerWidth,
        height: window.innerHeight,
        screenWidth: window.screen?.width || 0,
        screenHeight: window.screen?.height || 0,
      },
      devicePixelRatio: window.devicePixelRatio || 1,
    });
  }

  function scheduleHello() {
    window.clearTimeout(state.helloTimer);
    state.helloTimer = window.setTimeout(sendHello, 350);
  }

  function websocketUrl() {
    const scheme = window.location.protocol === "https:" ? "wss:" : "ws:";
    return `${scheme}//${window.location.host}/ws`;
  }

  async function lockLandscape() {
    if (!document.fullscreenElement) return false;
    try {
      if (screen.orientation && typeof screen.orientation.lock === "function") {
        await screen.orientation.lock("landscape");
        return true;
      }
      const legacyLock =
        screen.lockOrientation ||
        screen.mozLockOrientation ||
        screen.msLockOrientation;
      if (typeof legacyLock === "function") {
        const result = legacyLock.call(screen, "landscape");
        if (result && typeof result.then === "function") await result;
        return result !== false;
      }
    } catch (_) {
      /* Orientation locking is not supported on every mobile browser. */
    }
    return false;
  }

  function unlockOrientation() {
    try {
      if (screen.orientation && typeof screen.orientation.unlock === "function") {
        screen.orientation.unlock();
      } else if (typeof screen.unlockOrientation === "function") {
        screen.unlockOrientation();
      }
    } catch (_) {
      /* ignore */
    }
  }

  async function enterFullscreen() {
    if (document.fullscreenEnabled && !document.fullscreenElement) {
      try {
        await document.documentElement.requestFullscreen({ navigationUI: "hide" });
      } catch (_) {
        /* iPhone Safari has no Fullscreen API; the page still fills the screen. */
      }
    }
    if (document.fullscreenElement) {
      await lockLandscape();
    }
  }

  function exitFullscreen() {
    unlockOrientation();
    if (document.fullscreenElement && document.exitFullscreen) {
      document.exitFullscreen().catch(() => {});
    }
  }

  function wakeKeepAliveWanted() {
    return state.keepAwake && state.connected && document.visibilityState === "visible";
  }

  function wakeLockApiAvailable() {
    return typeof navigator.wakeLock?.request === "function";
  }

  async function playWakeVideo(generation) {
    if (!wakeVideo) return false;
    state.wakeVideoOwner = generation;
    // iOS stops treating a muted video as active media and lets the screen
    // sleep. Keep the element unmuted; its audio track is silent.
    wakeVideo.muted = false;
    try {
      await wakeVideo.play();
    } catch (_) {
      if (state.wakeVideoOwner === generation) {
        state.wakeVideoOwner = null;
        state.wakeVideoActive = false;
      }
      return false;
    }
    if (state.wakeVideoOwner !== generation) {
      // A newer acquire/release took over while play() was pending. Only a
      // released state (no newer owner) needs to stop this stale playback.
      if (state.wakeVideoOwner === null) wakeVideo.pause();
      return false;
    }
    if (generation !== state.wakeGeneration || !wakeKeepAliveWanted()) {
      state.wakeVideoOwner = null;
      wakeVideo.pause();
      state.wakeVideoActive = false;
      return false;
    }
    state.wakeVideoActive = true;
    return true;
  }

  async function acquireWakeKeepAlive(generation) {
    if (wakeLockApiAvailable()) {
      try {
        const lock = await navigator.wakeLock.request("screen");
        if (generation !== state.wakeGeneration || !wakeKeepAliveWanted()) {
          lock.release().catch(() => {});
          return false;
        }
        state.wakeLock = lock;
        lock.addEventListener("release", () => {
          if (state.wakeLock !== lock) return;
          state.wakeLock = null;
          if (wakeKeepAliveWanted() && !state.wakeVideoActive) {
            state.wakeGestureRetry = true;
          }
        });
        return true;
      } catch (_) {
        // Some browsers expose Wake Lock but deny it (for example under strict
        // power saving). Fall through to the local silent video fallback.
        if (generation !== state.wakeGeneration || !wakeKeepAliveWanted()) {
          return false;
        }
      }
    }
    // Wake Lock requires a secure context. The phone page is usually opened
    // over plain HTTP on the LAN, so use the silent-video fallback there.
    return playWakeVideo(generation);
  }

  function requestWakeLock() {
    if (!wakeKeepAliveWanted()) return Promise.resolve(false);
    if (state.wakeLock || state.wakeVideoActive) return Promise.resolve(true);
    const generation = state.wakeGeneration;
    if (state.wakeRequest && state.wakeRequestGeneration === generation) {
      return state.wakeRequest;
    }
    const request = acquireWakeKeepAlive(generation)
      .then((active) => {
        if (active) {
          state.wakeGestureRetry = false;
        } else if (generation === state.wakeGeneration && wakeKeepAliveWanted()) {
          state.wakeGestureRetry = true;
        }
        return active;
      })
      .finally(() => {
        if (state.wakeRequest === request) state.wakeRequest = null;
      });
    state.wakeRequest = request;
    state.wakeRequestGeneration = generation;
    return request;
  }

  function releaseWakeLock() {
    state.wakeGeneration += 1;
    state.wakeRequest = null;
    state.wakeGestureRetry = false;
    const lock = state.wakeLock;
    state.wakeLock = null;
    if (lock) {
      lock.release().catch(() => {});
    }
    if (wakeVideo) {
      state.wakeVideoOwner = null;
      wakeVideo.pause();
      state.wakeVideoActive = false;
    }
  }

  function prewarmWakeVideo() {
    if (!state.keepAwake || wakeLockApiAvailable() || !wakeVideo) return;
    // Starting the unmuted video directly from the "start" tap gives mobile
    // browsers the user gesture they require for autoplay.
    wakeVideo.muted = false;
    wakeVideo.play().catch(() => {});
  }

  function activateWakeLock({ notify = false } = {}) {
    requestWakeLock().then((active) => {
      if (active) {
        state.wakeWarned = false;
        if (notify) showToast("屏幕常亮已开启");
        return;
      }
      if (!wakeKeepAliveWanted()) return;
      if (notify || !state.wakeWarned) {
        state.wakeWarned = true;
        showToast("无法保持屏幕常亮，请检查浏览器权限或省电模式", "error", 4000);
      }
    });
  }

  function startHeartbeat() {
    window.clearInterval(state.heartbeat);
    state.lastPong = Date.now();
    state.heartbeat = window.setInterval(() => {
      if (!state.connected) return;
      if (Date.now() - state.lastPong > 48000) {
        setStatus("连接心跳超时，正在断开。", "error");
        state.ws?.close();
        return;
      }
      send({ type: "ping", t: Date.now() });
    }, 15000);
  }

  function stopHeartbeat() {
    window.clearInterval(state.heartbeat);
    state.heartbeat = 0;
  }

  function showConnectLayer() {
    if (!osk.hidden) setOskOpen(false);
    closeConfig({ restoreFocus: false });
    connectLayer.classList.remove("is-hidden");
    hud.hidden = true;
    keyboardStatus.hidden = true;
    document.body.classList.remove("connected");
    hideDot();
    syncConsoleLayout();
  }

  function handleWelcome(message) {
    applyHostScreen(message.screen);
    if (typeof message.clients === "number") {
      specTransport.textContent = `WebSocket · ${message.clients} 在线`;
    }
    applyInputStatus(message.input);
    if (!state.inputAvailable) {
      hudText.textContent = "已连接 · 无鼠标权限";
    } else {
      hudText.textContent = state.hostScreen
        ? `已连接 · ${state.hostScreen.width}×${state.hostScreen.height}`
        : "已连接";
      hudText.title = "移动鼠标即可控制 Windows 光标";
    }
  }

  function handleMessage(event) {
    let message;
    try {
      message = JSON.parse(event.data);
    } catch (_) {
      return;
    }
    if (!message || typeof message !== "object") return;

    if (message.type === "welcome" || message.type === "hello") {
      handleWelcome(message);
    } else if (message.type === "busy") {
      state.connectError = message.message || "另一台设备正在控制。";
    } else if (message.type === "pong") {
      state.lastPong = Date.now();
    } else if (message.type === "error") {
      // Keys missing from the server-side allowlist are expected for
      // media/launcher keys; don't spam a toast for every one.
      if (!String(message.message || "").includes("unsupported key code")) {
        showToast(message.message || "服务器拒绝了请求", "error");
      }
    }
  }

  function finalizeDisconnect() {
    setKeyboardActive(false, true);
    stopHeartbeat();
    window.clearTimeout(state.helloTimer);
    state.connected = false;
    state.connecting = false;
    state.lastTouchpadTapAt = 0;
    state.pending = null;
    resetScrollStrip();
    if (state.raf) {
      cancelAnimationFrame(state.raf);
      state.raf = 0;
    }
    if (state.relative.raf) {
      cancelAnimationFrame(state.relative.raf);
      state.relative.raf = 0;
    }
    state.relative.dx = 0;
    state.relative.dy = 0;
    state.activePointers.clear();
    resetTouchMouseGesture();
    resetTouchpadGesture();
    releaseAllSideButtons();
    state.sideButtons.clear();
    state.sideHandledAt.clear();
    setSidePressedVisual(3, false);
    setSidePressedVisual(4, false);
    for (const timer of state.sideFlashTimers.values()) {
      window.clearTimeout(timer);
    }
    state.sideFlashTimers.clear();
    window.clearTimeout(state.rightClickTimer);
    rightClickBtn.classList.remove("is-fired");
    rightClickLabel.textContent = "右键";
    showConnectLayer();
    releaseWakeLock();
    setButtonBusy(false, "重新连接");
  }

  function stopReconnectTimers() {
    window.clearTimeout(state.reconnectTimer);
    window.clearInterval(state.reconnectCountdownTimer);
    state.reconnectTimer = 0;
    state.reconnectCountdownTimer = 0;
    state.reconnectDeadline = 0;
  }

  function hideReconnectLayer() {
    reconnectLayer.hidden = true;
    reconnectNowBtn.disabled = false;
  }

  function updateReconnectCountdown() {
    if (reconnectLayer.hidden) return;
    const remaining = Math.max(0, state.reconnectDeadline - Date.now());
    if (remaining <= 0) {
      reconnectCountdown.textContent = "正在重连…";
      return;
    }
    reconnectCountdown.textContent = `${Math.ceil(remaining / 1000)} 秒后自动重连`;
  }

  function showReconnectModal(reason) {
    reconnectLayer.hidden = false;
    reconnectTitle.textContent = "连接已断开";
    reconnectMessage.textContent = reason || "连接已断开，正在自动重新连接电脑…";
    reconnectKeyboard.hidden = !state.keyboardDesired;
    reconnectNowBtn.disabled = state.connecting;
    if (!state.connecting) reconnectNowBtn.focus({ preventScroll: true });
  }

  function scheduleAutoReconnect(reason) {
    if (!state.autoReconnect) return;
    stopReconnectTimers();
    state.reconnectAttempt += 1;
    const delay = Math.min(1000 * 2 ** Math.min(state.reconnectAttempt - 1, 3), 8000);
    state.reconnectDeadline = Date.now() + delay;
    showReconnectModal(reason);
    updateReconnectCountdown();
    state.reconnectCountdownTimer = window.setInterval(updateReconnectCountdown, 1000);
    state.reconnectTimer = window.setTimeout(() => {
      stopReconnectTimers();
      connect({ auto: true });
    }, delay);
  }

  function retryReconnectNow() {
    if (!state.autoReconnect || state.connecting || state.connected) return;
    stopReconnectTimers();
    reconnectNowBtn.disabled = true;
    reconnectCountdown.textContent = "正在重连…";
    connect({ auto: true });
  }

  function cancelAutoReconnect() {
    state.autoReconnect = false;
    state.keyboardDesired = false;
    stopReconnectTimers();
    hideReconnectLayer();
    setButtonBusy(false, "开始控制");
    setStatus("已取消自动重连。", "error");
    exitFullscreen();
    if (state.ws && !state.connected) {
      state.intentionalClose = true;
      try {
        state.ws.close(1000, "cancel reconnect");
      } catch (_) {
        state.ws = null;
        finalizeDisconnect();
      }
    }
  }

  function restoreKeyboardAfterReconnect() {
    if (!state.keyboardDesired || state.keyboardActive) return;
    setKeyboardActive(true, true);
  }

  function handleClose(event) {
    const wasIntentional = state.intentionalClose;
    const hadConnected = state.hadConnected;
    const refused = Boolean(state.connectError);
    const shouldAutoReconnect = !wasIntentional && state.autoReconnect;
    state.ws = null;
    state.intentionalClose = false;
    state.hadConnected = false;
    finalizeDisconnect();

    if (wasIntentional) {
      stopReconnectTimers();
      hideReconnectLayer();
      setStatus("已断开连接。");
      setButtonBusy(false, "开始控制");
      exitFullscreen();
      return;
    }

    if (shouldAutoReconnect) {
      let reason = "连接已断开，正在自动重新连接电脑…";
      if (refused && state.connectError) {
        reason = state.connectError;
      } else if (!hadConnected) {
        reason = "无法连接服务器，正在自动重试…";
      }
      state.connectError = "";
      scheduleAutoReconnect(reason);
      return;
    }

    if (state.connectError) {
      setStatus(state.connectError, "error");
      state.connectError = "";
    } else if (!hadConnected && event.code === 1006) {
      setStatus("无法连接服务器。请确认手机与电脑在同一 Wi-Fi，且服务器仍在运行。", "error");
    } else {
      setStatus("连接已断开。点击上方按钮重新连接。", "error");
    }
    showToast(refused ? "连接被拒绝" : "连接已断开", "error", 3000);
  }

  function connect({ auto = false } = {}) {
    if (state.connecting || state.connected) return;
    state.connecting = true;
    state.intentionalClose = false;
    state.hadConnected = false;
    state.connectError = "";

    if (auto) {
      stopReconnectTimers();
      reconnectNowBtn.disabled = true;
      reconnectMessage.textContent = "正在重新连接电脑…";
      reconnectCountdown.textContent = "正在重连…";
    } else {
      state.autoReconnect = true;
      state.reconnectAttempt = 0;
      stopReconnectTimers();
      hideReconnectLayer();
      setButtonBusy(true, "连接中…");
      setStatus("正在建立 WebSocket 连接…");
      enterFullscreen();
    }

    let ws;
    try {
      ws = new WebSocket(websocketUrl());
    } catch (error) {
      releaseWakeLock();
      state.connecting = false;
      if (state.autoReconnect) {
        scheduleAutoReconnect(`无法创建连接：${error.message}`);
      } else {
        setButtonBusy(false, "重新连接");
        setStatus(`无法创建连接：${error.message}`, "error");
      }
      return;
    }
    state.ws = ws;

    const timeout = window.setTimeout(() => {
      if (!state.connected && ws.readyState === WebSocket.CONNECTING) {
        if (state.autoReconnect) {
          reconnectCountdown.textContent = "连接超时，准备重试…";
        } else {
          setStatus("连接超时，请检查服务器地址。", "error");
        }
        ws.close();
      }
    }, 7000);

    ws.addEventListener("open", () => {
      window.clearTimeout(timeout);
      const reconnected = state.reconnectAttempt > 0;
      stopReconnectTimers();
      hideReconnectLayer();
      state.connected = true;
      state.connecting = false;
      state.hadConnected = true;
      state.connectError = "";
      state.pending = null;
      state.lastPong = Date.now();
      state.inputWarned = false;
      state.keyboardActive = false;
      keyboardStatus.hidden = true;
      keyboardBtn.classList.remove("is-active");
      keyboardBtn.setAttribute("aria-pressed", "false");
      document.body.classList.add("connected");
      connectLayer.classList.add("is-hidden");
      hud.hidden = true;
      resetMouseMonitor();
      state.reconnectAttempt = 0;
      hideDot();
      syncConsoleLayout();
      requestAnimationFrame(syncConsoleLayout);
      restoreKeyboardAfterReconnect();
      setButtonBusy(false, "重新连接");
      setStatus("");
      sendHello();
      startHeartbeat();
      activateWakeLock();
      showToast(
        reconnected ? "已恢复连接 · 移动鼠标控制电脑" : "已连接 · 移动鼠标控制电脑"
      );
      window.setTimeout(() => {
        if (state.connected && window.matchMedia?.("(orientation: portrait)").matches) {
          showToast("建议横屏使用；如果未自动旋转，请手动旋转手机", "", 4200);
        }
      }, 900);
    });

    ws.addEventListener("message", handleMessage);

    ws.addEventListener("error", () => {
      if (!state.connected) {
        if (state.autoReconnect) {
          reconnectCountdown.textContent = "连接失败，准备重试…";
        } else {
          setStatus("连接失败，请确认服务器仍在运行。", "error");
        }
      }
    });

    ws.addEventListener("close", (event) => {
      window.clearTimeout(timeout);
      handleClose(event);
    });
  }

  function disconnect() {
    closeConfig({ restoreFocus: false });
    state.autoReconnect = false;
    state.keyboardDesired = false;
    stopReconnectTimers();
    hideReconnectLayer();
    releaseAllSideButtons();
    if (state.keyboardActive) setKeyboardActive(false);
    if (!state.ws) {
      finalizeDisconnect();
      exitFullscreen();
      return;
    }
    state.intentionalClose = true;
    try {
      state.ws.close(1000, "user disconnect");
    } catch (_) {
      state.ws = null;
      finalizeDisconnect();
      exitFullscreen();
    }
  }

  function updateClickToggle() {
    clickToggle.setAttribute("aria-pressed", state.clickSync ? "true" : "false");
    clickToggle.querySelector(".toggle-state").textContent = state.clickSync ? "开" : "关";
  }

  function toggleClickSync() {
    state.clickSync = !state.clickSync;
    writeBool(storageKey, state.clickSync);
    updateClickToggle();
    if (!state.clickSync) releaseAllSideButtons();
    showToast(state.clickSync ? "点击同步已开启" : "点击同步已关闭");
  }

  function updateWakeLockUi() {
    keepAwakeToggle.setAttribute("aria-pressed", state.keepAwake ? "true" : "false");
    keepAwakeToggle.querySelector(".toggle-state").textContent = state.keepAwake ? "开" : "关";
  }

  function toggleKeepAwake() {
    state.keepAwake = !state.keepAwake;
    writeBool(keepAwakeStorageKey, state.keepAwake);
    updateWakeLockUi();
    if (!state.keepAwake) {
      releaseWakeLock();
      showToast("屏幕常亮已关闭");
      return;
    }
    if (!state.connected) {
      showToast("屏幕常亮已开启，连接后生效");
      return;
    }
    activateWakeLock({ notify: true });
  }

  function updateTouchpadUi() {
    touchpadBtn.classList.toggle("is-active", state.touchpadMode);
    touchpadBtn.setAttribute("aria-pressed", state.touchpadMode ? "true" : "false");
    wheelDirBtn.hidden = !state.touchpadMode;
    wheelDirBtn.textContent = state.touchpadNatural ? "滚轮 自然" : "滚轮 传统";
    wheelDirBtn.setAttribute("aria-pressed", state.touchpadNatural ? "true" : "false");
    touchpadSpeedBtn.hidden = !state.touchpadMode;
    touchpadSpeedBtn.textContent = `速度 ${state.touchpadSpeed.toFixed(1)}x`;
    touchpadSpeedBtn.setAttribute(
      "aria-label",
      `触控板速度 ${state.touchpadSpeed.toFixed(1)} 倍，点击切换`
    );
    touchpadOptionsRow.hidden = !state.touchpadMode;
    touchpadStateChip.hidden = !state.touchpadMode;
    touchpadStateChip.textContent = `触控板 ${state.touchpadSpeed.toFixed(1)}x`;
  }

  function openConfig() {
    if (!state.connected) return;
    configLayer.hidden = false;
    configBtn.setAttribute("aria-expanded", "true");
    renderMouseMonitor();
    configCloseBtn.focus({ preventScroll: true });
  }

  function closeConfig({ restoreFocus = true } = {}) {
    if (configLayer.hidden) return;
    configLayer.hidden = true;
    configBtn.setAttribute("aria-expanded", "false");
    if (restoreFocus && state.connected) {
      if (state.keyboardActive) {
        focusKeyboardSink();
      } else {
        configBtn.focus({ preventScroll: true });
      }
    }
  }

  function onConfigKeyDown(event) {
    if (!configLayer.hidden && event.code === "Escape") {
      event.preventDefault();
      event.stopPropagation();
      closeConfig();
    }
  }

  const OSK_SHIFT_DIGITS = "!@#$%^&*()";

  function oskShiftActive() {
    return state.oskMods.has("ShiftLeft") || state.oskMods.has("ShiftRight");
  }

  function updateOskLabels() {
    const shifted = oskShiftActive();
    for (const button of oskKeys.querySelectorAll(".osk-key")) {
      if (button.dataset.shiftLabel) {
        if (button.dataset.alpha === "true") {
          button.textContent = state.oskCaps || shifted
            ? button.dataset.shiftLabel
            : button.dataset.label;
        } else {
          button.textContent = shifted
            ? button.dataset.shiftLabel
            : button.dataset.label;
        }
      }
      if (button.dataset.modifier === "mod") {
        button.classList.toggle("is-active", state.oskMods.has(button.dataset.code));
      }
      if (button.dataset.modifier === "caps") {
        button.classList.toggle("is-active", state.oskCaps);
      }
    }
  }

  function updateOskToggle() {
    const open = !osk.hidden;
    oskBtn.textContent = open ? "收起键盘" : "显示键盘";
    oskBtn.setAttribute("aria-pressed", open ? "true" : "false");
  }

  function sendOskKey(code, action) {
    send({ type: "key", action, code, repeat: false }, true);
  }

  function resetOskModifiers() {
    state.oskMods.clear();
    state.oskCaps = false;
    updateOskLabels();
  }

  function onOskKeyClick(event) {
    const button = event.target.closest(".osk-key");
    if (!button) return;
    event.preventDefault();
    if (state.oskSuppressClicks) return;
    if (button.dataset.modifier === "caps") {
      state.oskCaps = !state.oskCaps;
      updateOskLabels();
      return;
    }
    if (button.dataset.modifier === "mod") {
      const code = button.dataset.code;
      if (state.oskMods.has(code)) state.oskMods.delete(code);
      else state.oskMods.add(code);
      updateOskLabels();
      return;
    }
    if (!state.connected) return;

    const code = button.dataset.code;
    if (!code) return;
    const mods = new Set(state.oskMods);
    if (state.oskCaps && button.dataset.alpha === "true") {
      mods.add("ShiftLeft");
    }
    const modifierList = [...mods];
    for (const modifier of modifierList) sendOskKey(modifier, "down");
    sendOskKey(code, "down");
    sendOskKey(code, "up");
    for (const modifier of modifierList.reverse()) sendOskKey(modifier, "up");
    state.oskMods.clear();
    updateOskLabels();
  }

  function buildOnScreenKeyboard() {
    const addRow = (keys) => {
      const row = document.createElement("div");
      row.className = "osk-row";
      for (const key of keys) {
        const button = document.createElement("button");
        button.type = "button";
        button.className = "osk-key";
        if (key.className) button.className += ` ${key.className}`;
        button.dataset.code = key.code;
        button.dataset.label = key.label;
        if (key.shift) button.dataset.shiftLabel = key.shift;
        if (key.alpha) button.dataset.alpha = "true";
        if (key.modifier) button.dataset.modifier = key.modifier;
        button.setAttribute("aria-label", key.shift ? `${key.label} / ${key.shift}` : key.label);
        button.textContent = key.label;
        row.appendChild(button);
      }
      oskKeys.appendChild(row);
    };

    const plain = (code, label, extra = {}) => ({ code, label, ...extra });
    const digit = (value, shift) => plain(`Digit${value}`, value, { shift });
    const letter = (value) =>
      plain(`Key${value.toUpperCase()}`, value, { alpha: true, shift: value.toUpperCase() });
    const punctuation = (code, label, shift, extra = {}) =>
      plain(code, label, { shift, ...extra });
    const fn = (n) => plain(`F${n}`, `F${n}`, { className: "is-fn" });
    const modifier = (code, label, className = "is-modifier") =>
      plain(code, label, { modifier: "mod", className });

    addRow([
      plain("Escape", "Esc", { className: "is-command" }),
      ...Array.from({ length: 12 }, (_, index) => fn(index + 1)),
      plain("Backspace", "⌫", { className: "is-command is-backspace" }),
    ]);
    addRow([
      punctuation("Backquote", "`", "~"),
      ..."1234567890".split("").map((value, index) =>
        digit(value, OSK_SHIFT_DIGITS[index])
      ),
      punctuation("Minus", "-", "_"),
      punctuation("Equal", "=", "+"),
      plain("Delete", "Del", { className: "is-command" }),
    ]);
    addRow([
      plain("Tab", "Tab", { className: "is-command is-tab" }),
      ..."qwertyuiop".split("").map(letter),
      punctuation("BracketLeft", "[", "{"),
      punctuation("BracketRight", "]", "}"),
      punctuation("Backslash", "\\", "|"),
    ]);
    addRow([
      plain("CapsLock", "Caps", { modifier: "caps", className: "is-modifier is-caps" }),
      ..."asdfghjkl".split("").map(letter),
      punctuation("Semicolon", ";", ":"),
      punctuation("Quote", "'", '"'),
      plain("Enter", "↵", { className: "is-command is-enter" }),
    ]);
    addRow([
      modifier("ShiftLeft", "Shift", "is-modifier is-shift"),
      ..."zxcvbnm".split("").map(letter),
      punctuation("Comma", ",", "<"),
      punctuation("Period", ".", ">"),
      punctuation("Slash", "/", "?"),
      modifier("ShiftRight", "Shift", "is-modifier is-shift"),
    ]);
    addRow([
      modifier("ControlLeft", "Ctrl", "is-modifier is-ctrl"),
      modifier("MetaLeft", "Win", "is-modifier is-win"),
      modifier("AltLeft", "Alt", "is-modifier is-alt"),
      plain("Space", "空格", { className: "is-space" }),
      modifier("AltRight", "Alt", "is-modifier is-alt"),
      modifier("ControlRight", "Ctrl", "is-modifier is-ctrl"),
      plain("ArrowLeft", "←", { className: "is-arrow" }),
      plain("ArrowUp", "↑", { className: "is-arrow" }),
      plain("ArrowDown", "↓", { className: "is-arrow" }),
      plain("ArrowRight", "→", { className: "is-arrow" }),
    ]);
  }

  function setOskOpen(open) {
    if (open === !osk.hidden) return;
    if (open && !state.connected) return;
    if (open) {
      closeConfig({ restoreFocus: false });
      osk.hidden = false;
      hud.hidden = false;
      document.body.classList.add("osk-open");
      resetOskModifiers();
      resetOskTouchGesture();
      state.oskSuppressClicks = false;
      window.clearTimeout(state.oskSuppressTimer);
    } else {
      osk.hidden = true;
      hud.hidden = true;
      document.body.classList.remove("osk-open");
      resetOskModifiers();
      resetOskTouchGesture();
      if (state.connected && state.keyboardActive) {
        focusKeyboardSink();
      } else if (osk.contains(document.activeElement)) {
        document.activeElement.blur();
      }
    }
    updateOskToggle();
    syncConsoleLayout();
  }

  function resetOskTouchGesture() {
    state.oskTouches.clear();
    state.oskTouchStartAt = 0;
    state.oskTouchMax = 0;
    state.oskMultiStartAt = 0;
    state.oskMultiArmed = false;
    state.oskMultiMoved = false;
  }

  function armOskClickSuppression(delay = 500) {
    state.oskSuppressClicks = true;
    window.clearTimeout(state.oskSuppressTimer);
    state.oskSuppressTimer = window.setTimeout(() => {
      state.oskSuppressClicks = false;
    }, delay);
  }

  function onOskTouchStart(event) {
    if (osk.hidden || event.pointerType !== "touch") return;
    const now = performance.now();
    if (state.oskTouches.size === 0) {
      state.oskTouchStartAt = now;
      state.oskTouchMax = 0;
    }
    state.oskTouches.set(event.pointerId, {
      startX: event.clientX,
      startY: event.clientY,
    });
    state.oskTouchMax = Math.max(state.oskTouchMax, state.oskTouches.size);
    if (state.oskTouches.size === 3) {
      state.oskMultiStartAt = now;
      state.oskMultiArmed = now - state.oskTouchStartAt <= 400;
      state.oskMultiMoved = false;
      state.oskSuppressClicks = true;
      window.clearTimeout(state.oskSuppressTimer);
      event.preventDefault();
      event.stopPropagation();
    } else if (state.oskTouches.size > 4) {
      state.oskMultiArmed = false;
      state.oskMultiMoved = true;
      state.oskSuppressClicks = true;
      window.clearTimeout(state.oskSuppressTimer);
      event.preventDefault();
    }
  }

  function onOskTouchMove(event) {
    const touch = state.oskTouches.get(event.pointerId);
    if (!touch) return;
    if (state.oskTouchMax >= 3) {
      if (
        Math.abs(event.clientX - touch.startX) > 8 ||
        Math.abs(event.clientY - touch.startY) > 8
      ) {
        state.oskMultiMoved = true;
      }
      event.preventDefault();
    }
  }

  function onOskTouchEnd(event) {
    if (!state.oskTouches.has(event.pointerId)) return;
    state.oskTouches.delete(event.pointerId);
    if (state.oskTouches.size > 0) return;

    const maxTouches = state.oskTouchMax;
    const multiTap =
      maxTouches >= 3 &&
      state.oskMultiArmed &&
      !state.oskMultiMoved &&
      performance.now() - state.oskMultiStartAt <= 350;
    resetOskTouchGesture();
    if (maxTouches >= 3) armOskClickSuppression();
    if (multiTap) setOskOpen(false);
  }

  function onOskTouchCancel(event) {
    if (!state.oskTouches.has(event.pointerId)) return;
    state.oskTouches.delete(event.pointerId);
    if (state.oskTouches.size > 0) return;
    const wasMulti = state.oskTouchMax >= 3;
    resetOskTouchGesture();
    if (wasMulti) armOskClickSuppression();
  }

  function onOskClickCapture(event) {
    if (!state.oskSuppressClicks) return;
    event.preventDefault();
    event.stopPropagation();
  }

  function toggleOnScreenKeyboard() {
    setOskOpen(osk.hidden);
  }

  function toggleTouchpadMode() {
    if (!state.connected) return;
    state.touchpadMode = !state.touchpadMode;
    state.lastTouchpadTapAt = 0;
    writeBool(touchpadStorageKey, state.touchpadMode);
    resetTouchpadGesture();
    updateTouchpadUi();
    syncConsoleLayout();
    showToast(state.touchpadMode ? "触控板模式已开启" : "触控板模式已关闭");
  }

  function toggleWheelDirection() {
    state.touchpadNatural = !state.touchpadNatural;
    writeBool(touchpadDirectionKey, state.touchpadNatural);
    updateTouchpadUi();
    showToast(state.touchpadNatural ? "滚轮方向：自然" : "滚轮方向：传统");
  }

  function cycleTouchpadSpeed() {
    if (!state.touchpadMode) return;
    const index = TOUCHPAD_SPEEDS.indexOf(state.touchpadSpeed);
    state.touchpadSpeed = TOUCHPAD_SPEEDS[(index + 1) % TOUCHPAD_SPEEDS.length];
    writeNumber(touchpadSpeedKey, state.touchpadSpeed);
    updateTouchpadUi();
    showToast(`触控板速度：${state.touchpadSpeed.toFixed(1)}x`);
  }

  function focusKeyboardSink() {
    if (!state.keyboardActive) return;
    try {
      keySink.focus({ preventScroll: true });
    } catch (_) {
      keySink.focus();
    }
  }

  function setKeyboardActive(active, quiet = false) {
    if (active && !state.connected) return;
    if (active === state.keyboardActive) {
      if (active) focusKeyboardSink();
      return;
    }

    state.keyboardActive = active;
    keyboardBtn.classList.toggle("is-active", active);
    keyboardBtn.setAttribute("aria-pressed", active ? "true" : "false");
    keyboardStatus.hidden = !active;
    keyboardStateChip.hidden = !active;
    keyboardStateChip.textContent = active ? "⌨ 开" : "";
    syncConsoleLayout();

    if (active) {
      focusKeyboardSink();
      if (!quiet) {
        showToast("键盘捕获已开启，实体键盘按键将发送到电脑");
      }
      return;
    }

    if (state.connected) {
      send({ type: "key_reset" }, true);
    }
    keySink.blur();
    if (!quiet) {
      showToast("键盘捕获已关闭，按键已释放");
    }
  }

  function toggleKeyboard() {
    if (!state.connected) return;
    state.keyboardDesired = !state.keyboardActive;
    setKeyboardActive(state.keyboardDesired);
  }

  function onKeyboardDown(event) {
    if (!state.connected || !state.keyboardActive) return;
    if (!event.code || event.isComposing) return;
    event.preventDefault();
    event.stopPropagation();
    send(
      {
        type: "key",
        action: "down",
        code: event.code,
        repeat: Boolean(event.repeat),
      },
      true
    );
  }

  function onKeyboardUp(event) {
    if (!state.connected || !state.keyboardActive) return;
    if (!event.code || event.isComposing) return;
    event.preventDefault();
    event.stopPropagation();
    send(
      {
        type: "key",
        action: "up",
        code: event.code,
      },
      true
    );
  }

  function clearTouchpadDragTimer(gesture) {
    if (gesture.dragTimer) {
      window.clearTimeout(gesture.dragTimer);
      gesture.dragTimer = 0;
    }
  }

  function cancelTouchpadDrag(gesture) {
    clearTouchpadDragTimer(gesture);
    gesture.dragArmed = false;
    if (!gesture.dragging) return;
    gesture.dragging = false;
    if (state.connected) sendButtonAtCursor(0, "up");
  }

  // Only a second press held for the full delay becomes a drag. Releasing
  // sooner is still an ordinary second click, which lets the host recognize
  // a normal double-click.
  function armTouchpadDrag(gesture) {
    clearTouchpadDragTimer(gesture);
    gesture.dragArmed = true;
    gesture.dragTimer = window.setTimeout(() => {
      gesture.dragTimer = 0;
      if (!state.connected || !state.touchpadMode || !state.clickSync) return;
      if (gesture.touches.size !== 1 || !gesture.dragArmed || gesture.dragging) {
        return;
      }
      state.lastTouchpadTapAt = 0;
      gesture.dragArmed = false;
      gesture.dragging = true;
      sendButtonAtCursor(0, "down");
    }, TOUCHPAD_DRAG_HOLD_MS);
  }

  function resetTouchpadGesture() {
    const gesture = state.touchpadGesture;
    cancelTouchpadDrag(gesture);
    for (const pointerId of gesture.touches.keys()) {
      try {
        if (pad.hasPointerCapture?.(pointerId)) {
          pad.releasePointerCapture(pointerId);
        }
      } catch (_) {
        /* ignore */
      }
    }
    gesture.touches.clear();
    gesture.maxTouches = 0;
    gesture.startAt = 0;
    gesture.startX = 0;
    gesture.startY = 0;
    gesture.singleMoved = false;
    gesture.moveDx = 0;
    gesture.moveDy = 0;
    gesture.twoStartAt = 0;
    gesture.twoStartX = 0;
    gesture.twoStartY = 0;
    gesture.lastAverageX = 0;
    gesture.lastAverageY = 0;
    gesture.scrollAxis = null;
    gesture.twoMoved = false;
    gesture.scrolled = false;
    gesture.scrollAccum = 0;
    gesture.dragging = false;
    gesture.secondTap = false;
    gesture.dragArmed = false;
    gesture.dragTimer = 0;
    gesture.threeStartAt = 0;
    gesture.threeStartX = 0;
    gesture.threeStartY = 0;
    gesture.threeArmed = false;
    gesture.threeMoved = false;
    gesture.fourStartAt = 0;
    gesture.fourStartX = 0;
    gesture.fourStartY = 0;
    gesture.fourArmed = false;
    gesture.fourMoved = false;
  }

  function touchpadAverage() {
    const touches = [...state.touchpadGesture.touches.values()];
    if (touches.length === 0) return { x: 0, y: 0 };
    let x = 0;
    let y = 0;
    for (const touch of touches) {
      x += touch.x;
      y += touch.y;
    }
    return { x: x / touches.length, y: y / touches.length };
  }

  function sendTouchpadWheel(delta, horizontal = false) {
    if (!delta) return;
    state.pending = null;
    send(
      {
        type: "wheel",
        delta,
        horizontal,
      },
      true
    );
  }

  function handleTouchpadDown(event) {
    if (!state.touchpadMode || event.pointerType !== "touch") return false;
    event.preventDefault();
    state.lastPointerType = "touch";
    const gesture = state.touchpadGesture;
    gesture.touches.set(event.pointerId, { x: event.clientX, y: event.clientY });
    try {
      pad.setPointerCapture(event.pointerId);
    } catch (_) {
      /* ignore */
    }

    if (gesture.touches.size === 1) {
      const now = performance.now();
      // Location is intentionally not compared with the first tap.
      const secondTap =
        state.lastTouchpadTapAt > 0 &&
        now - state.lastTouchpadTapAt <= TOUCHPAD_DOUBLE_TAP_MS;
      gesture.maxTouches = 1;
      gesture.startAt = now;
      gesture.startX = event.clientX;
      gesture.startY = event.clientY;
      gesture.singleMoved = false;
      gesture.moveDx = 0;
      gesture.moveDy = 0;
      gesture.twoStartAt = 0;
      gesture.twoStartX = 0;
      gesture.twoStartY = 0;
      gesture.lastAverageY = 0;
      gesture.twoMoved = false;
      gesture.scrolled = false;
      gesture.scrollAccum = 0;
      gesture.threeStartAt = 0;
      gesture.threeStartX = 0;
      gesture.threeStartY = 0;
      gesture.threeArmed = false;
      gesture.threeMoved = false;
      gesture.fourStartAt = 0;
      gesture.fourStartX = 0;
      gesture.fourStartY = 0;
      gesture.fourArmed = false;
      gesture.fourMoved = false;
      gesture.secondTap = secondTap;
      clearTouchpadDragTimer(gesture);
      gesture.dragArmed = false;
      if (secondTap) armTouchpadDrag(gesture);
      return true;
    }

    if (gesture.touches.size === 2) {
      state.lastTouchpadTapAt = 0;
      cancelTouchpadDrag(gesture);
      gesture.secondTap = false;
      gesture.maxTouches = 2;
      const average = touchpadAverage();
      gesture.twoStartAt = performance.now();
      gesture.twoStartX = average.x;
      gesture.twoStartY = average.y;
      gesture.lastAverageX = average.x;
      gesture.lastAverageY = average.y;
      gesture.scrollAxis = null;
      gesture.twoMoved = false;
      gesture.scrolled = false;
      gesture.scrollAccum = 0;
      return true;
    }

    gesture.maxTouches = Math.max(gesture.maxTouches, gesture.touches.size);
    gesture.twoMoved = true;
    if (gesture.touches.size === 3) {
      const average = touchpadAverage();
      const now = performance.now();
      gesture.threeStartAt = now;
      gesture.threeStartX = average.x;
      gesture.threeStartY = average.y;
      gesture.threeArmed = !gesture.singleMoved && now - gesture.startAt <= 400;
      gesture.threeMoved = false;
    }
    if (gesture.touches.size === 4) {
      const average = touchpadAverage();
      const now = performance.now();
      gesture.fourStartAt = now;
      gesture.fourStartX = average.x;
      gesture.fourStartY = average.y;
      gesture.fourArmed = !gesture.singleMoved && now - gesture.startAt <= 400;
      gesture.fourMoved = false;
    } else if (gesture.touches.size > 4) {
      gesture.fourArmed = false;
      gesture.fourMoved = true;
    }
    return true;
  }

  function handleTouchpadMove(event) {
    if (!state.touchpadMode || event.pointerType !== "touch") return false;
    const gesture = state.touchpadGesture;
    const touch = gesture.touches.get(event.pointerId);
    if (!touch) return false;
    event.preventDefault();
    const dx = event.clientX - touch.x;
    const dy = event.clientY - touch.y;
    touch.x = event.clientX;
    touch.y = event.clientY;

    if (gesture.dragging) {
      queueRelative(dx, dy);
      moveDot(event.clientX, event.clientY);
      showDot();
      return true;
    }

    if (gesture.maxTouches >= 4) {
      const average = touchpadAverage();
      if (
        Math.abs(average.x - gesture.fourStartX) > 8 ||
        Math.abs(average.y - gesture.fourStartY) > 8
      ) {
        gesture.fourMoved = true;
      }
      return true;
    }

    if (gesture.maxTouches === 3) {
      const average = touchpadAverage();
      if (
        Math.abs(average.x - gesture.threeStartX) > 8 ||
        Math.abs(average.y - gesture.threeStartY) > 8
      ) {
        gesture.threeMoved = true;
      }
      return true;
    }

    if (gesture.maxTouches >= 2) {
      if (gesture.touches.size < 2) return true;
      const average = touchpadAverage();
      const deltaX = average.x - gesture.lastAverageX;
      const deltaY = average.y - gesture.lastAverageY;
      gesture.lastAverageX = average.x;
      gesture.lastAverageY = average.y;
      const totalX = average.x - gesture.twoStartX;
      const totalY = average.y - gesture.twoStartY;
      if (Math.abs(totalX) > 8 || Math.abs(totalY) > 8) {
        if (!gesture.twoMoved) {
          gesture.twoMoved = true;
          gesture.scrollAxis = Math.abs(totalX) >= Math.abs(totalY) ? "x" : "y";
        }
      }
      if (!gesture.twoMoved || !state.clickSync) return true;

      const delta = gesture.scrollAxis === "x" ? deltaX : deltaY;
      gesture.scrollAccum += delta;
      const direction =
        gesture.scrollAxis === "x"
          ? state.touchpadNatural
            ? -1
            : 1
          : state.touchpadNatural
            ? 1
            : -1;
      while (Math.abs(gesture.scrollAccum) >= 40) {
        const steps = Math.trunc(gesture.scrollAccum / 40);
        gesture.scrollAccum -= steps * 40;
        sendTouchpadWheel(steps * 120 * direction, gesture.scrollAxis === "x");
        gesture.scrolled = true;
      }
      return true;
    }

    if (gesture.touches.size !== 1) return true;
    const totalX = event.clientX - gesture.startX;
    const totalY = event.clientY - gesture.startY;
    if (gesture.dragArmed && !gesture.dragging) {
      if (Math.hypot(totalX, totalY) <= TOUCHPAD_DRAG_SLOP) {
        return true;
      }
      clearTouchpadDragTimer(gesture);
      gesture.dragArmed = false;
      gesture.secondTap = false;
      state.lastTouchpadTapAt = 0;
      gesture.singleMoved = true;
      queueRelative(totalX, totalY);
      moveDot(event.clientX, event.clientY);
      showDot();
      return true;
    }
    if (!gesture.singleMoved && Math.hypot(totalX, totalY) < 4) {
      gesture.moveDx += dx;
      gesture.moveDy += dy;
      return true;
    }

    if (!gesture.singleMoved) {
      clearTouchpadDragTimer(gesture);
      gesture.dragArmed = false;
      state.lastTouchpadTapAt = 0;
      gesture.singleMoved = true;
      gesture.moveDx += dx;
      gesture.moveDy += dy;
      queueRelative(gesture.moveDx, gesture.moveDy);
      gesture.moveDx = 0;
      gesture.moveDy = 0;
    } else {
      queueRelative(dx, dy);
    }
    moveDot(event.clientX, event.clientY);
    showDot();
    return true;
  }

  function handleTouchpadUp(event) {
    if (!state.touchpadMode || event.pointerType !== "touch") return false;
    const gesture = state.touchpadGesture;
    if (!gesture.touches.has(event.pointerId)) return false;
    event.preventDefault();
    gesture.touches.delete(event.pointerId);
    try {
      if (pad.hasPointerCapture?.(event.pointerId)) {
        pad.releasePointerCapture(event.pointerId);
      }
    } catch (_) {
      /* ignore */
    }
    if (gesture.touches.size > 0) return true;
    clearTouchpadDragTimer(gesture);

    if (gesture.dragging) {
      sendButtonAtCursor(0, "up");
      gesture.dragging = false;
      resetTouchpadGesture();
      return true;
    }

    if (gesture.maxTouches >= 4) {
      const fourTap =
        gesture.fourArmed &&
        !gesture.fourMoved &&
        performance.now() - gesture.fourStartAt <= 350;
      if (fourTap) toggleOnScreenKeyboard();
      resetTouchpadGesture();
      return true;
    }

    if (gesture.maxTouches === 3) {
      const threeTap =
        gesture.threeArmed &&
        !gesture.threeMoved &&
        performance.now() - gesture.threeStartAt <= 350;
      if (threeTap) toggleOnScreenKeyboard();
      resetTouchpadGesture();
      return true;
    }

    const multi = gesture.maxTouches >= 2;
    const duration = performance.now() - (multi ? gesture.twoStartAt : gesture.startAt);
    const moved = multi
      ? gesture.singleMoved || gesture.twoMoved || gesture.scrolled
      : gesture.singleMoved;
    const clickable = multi
      ? duration <= 320
      : gesture.secondTap || duration <= TOUCHPAD_TAP_MS;
    if (state.clickSync && !moved && clickable) {
      if (multi) {
        sendButtonAtCursor(2, "down");
        sendButtonAtCursor(2, "up");
        flashRightClick();
      } else {
        sendButtonAtCursor(0, "down");
        sendButtonAtCursor(0, "up");
        state.lastTouchpadTapAt = performance.now();
      }
    }
    resetTouchpadGesture();
    return true;
  }

  function handleTouchpadCancel(event) {
    if (!state.touchpadMode || event.pointerType !== "touch") return false;
    state.lastTouchpadTapAt = 0;
    resetTouchpadGesture();
    return true;
  }

  function scrollStripAtPoint(event) {
    for (const strip of scrollStrips) {
      const rect = strip.getBoundingClientRect();
      if (
        rect.width > 1 &&
        event.clientX >= rect.left &&
        event.clientX <= rect.right &&
        event.clientY >= rect.top &&
        event.clientY <= rect.bottom
      ) {
        return strip;
      }
    }
    return null;
  }

  function beginScrollStrip(event, strip) {
    event.preventDefault();
    state.stripPointerId = event.pointerId;
    state.stripElement = strip;
    state.stripLastY = event.clientY;
    state.stripAccum = 0;
    state.lastPointerType = "touch";
    try {
      pad.setPointerCapture(event.pointerId);
    } catch (_) {
      /* ignore */
    }
    strip.classList.add("is-active");
  }

  function moveScrollStrip(event) {
    event.preventDefault();
    if (!state.clickSync) return;
    state.stripAccum += event.clientY - state.stripLastY;
    state.stripLastY = event.clientY;
    const direction = state.touchpadNatural ? 1 : -1;
    while (Math.abs(state.stripAccum) >= 40) {
      const steps = Math.trunc(state.stripAccum / 40);
      state.stripAccum -= steps * 40;
      sendTouchpadWheel(steps * 120 * direction);
    }
  }

  function resetScrollStrip(event, releaseCapture = true) {
    const pointerId = state.stripPointerId;
    const strip = state.stripElement;
    state.stripPointerId = null;
    state.stripElement = null;
    state.stripLastY = 0;
    state.stripAccum = 0;
    if (strip) strip.classList.remove("is-active");
    if (releaseCapture && pointerId !== null) {
      try {
        if (pad.hasPointerCapture?.(pointerId)) {
          pad.releasePointerCapture(pointerId);
        }
      } catch (_) {
        /* ignore */
      }
    }
    if (event) event.preventDefault();
  }

  function resetTouchMouseGesture() {
    const gesture = state.touchMouseGesture;
    const pointerIds = [...gesture.touches.keys()];
    gesture.touches.clear();
    gesture.maxTouches = 0;
    gesture.startedAt = 0;
    gesture.tapAt = 0;
    gesture.tapArmed = false;
    gesture.moved = false;
    for (const pointerId of pointerIds) {
      try {
        if (pad.hasPointerCapture?.(pointerId)) {
          pad.releasePointerCapture(pointerId);
        }
      } catch (_) {
        /* ignore */
      }
    }
  }

  function updateTouchMouseTap(gesture, count, now) {
    if (count === 3 || count === 4) {
      gesture.tapAt = now;
      gesture.tapArmed = !gesture.moved && now - gesture.startedAt <= 400;
    } else if (count > 4) {
      gesture.tapArmed = false;
      gesture.moved = true;
    }
  }

  function beginTouchMouse(event) {
    event.preventDefault();
    const gesture = state.touchMouseGesture;
    const now = performance.now();
    if (gesture.touches.size === 0) {
      gesture.maxTouches = 0;
      gesture.startedAt = now;
      gesture.tapAt = 0;
      gesture.tapArmed = false;
      gesture.moved = false;
    }
    const point = pointFromEvent(event);
    gesture.touches.set(event.pointerId, {
      startX: event.clientX,
      startY: event.clientY,
      startPoint: point,
      downSent: false,
    });
    gesture.maxTouches = Math.max(gesture.maxTouches, gesture.touches.size);
    updateTouchMouseTap(gesture, gesture.touches.size, now);
    state.lastPointerType = "touch";
    state.lastPoint = point;
    moveDot(event.clientX, event.clientY);
    showDot();
    try {
      pad.setPointerCapture(event.pointerId);
    } catch (_) {
      /* ignore */
    }
  }

  function moveTouchMouse(event) {
    const gesture = state.touchMouseGesture;
    const entry = gesture.touches.get(event.pointerId);
    if (!entry) return false;
    if (Math.hypot(event.clientX - entry.startX, event.clientY - entry.startY) <= 4) {
      return true;
    }
    gesture.moved = true;
    if (!entry.downSent && state.clickSync) {
      entry.downSent = true;
      sendButton(entry.startPoint, 0, "down");
    }
    return true;
  }

  function endTouchMouse(event, cancelled = false) {
    const gesture = state.touchMouseGesture;
    const entry = gesture.touches.get(event.pointerId);
    if (!entry) return false;
    const point = pointFromEvent(event);
    const keyboardCandidate =
      gesture.tapArmed && !gesture.moved && gesture.maxTouches >= 3 && gesture.maxTouches <= 4;
    if (entry.downSent) {
      sendButton(point, 0, "up");
    } else if (!keyboardCandidate && state.clickSync) {
      sendButton(entry.startPoint, 0, "down");
      sendButton(point, 0, "up");
    }
    gesture.touches.delete(event.pointerId);
    try {
      if (pad.hasPointerCapture?.(event.pointerId)) {
        pad.releasePointerCapture(event.pointerId);
      }
    } catch (_) {
      /* ignore */
    }
    if (gesture.touches.size > 0) return true;
    const keyboardTap =
      !cancelled &&
      keyboardCandidate &&
      performance.now() - gesture.tapAt <= 350;
    resetTouchMouseGesture();
    if (keyboardTap) toggleOnScreenKeyboard();
    return true;
  }

  function cancelTouchMouse(event) {
    const gesture = state.touchMouseGesture;
    const entry = gesture.touches.get(event.pointerId);
    if (!entry) return false;
    gesture.tapArmed = false;
    gesture.moved = true;
    if (entry.downSent) {
      const hasCoordinates =
        Number.isFinite(event.clientX) && Number.isFinite(event.clientY);
      sendButton(hasCoordinates ? pointFromEvent(event) : entry.startPoint, 0, "up");
    }
    gesture.touches.delete(event.pointerId);
    try {
      if (pad.hasPointerCapture?.(event.pointerId)) {
        pad.releasePointerCapture(event.pointerId);
      }
    } catch (_) {
      /* ignore */
    }
    if (gesture.touches.size === 0) resetTouchMouseGesture();
    return true;
  }

  function onPointerMove(event) {
    if (!state.connected) return;
    if (event.pointerId === state.stripPointerId) {
      moveScrollStrip(event);
      return;
    }
    if (event.pointerType === "touch" && state.stripPointerId !== null) return;
    if (state.touchpadMode && event.pointerType === "touch") {
      handleTouchpadMove(event);
      return;
    }
    if (event.pointerType === "touch") moveTouchMouse(event);
    state.lastPointerType = event.pointerType || "mouse";
    const point = pointFromEvent(event);
    state.lastPoint = point;
    moveDot(event.clientX, event.clientY);
    showDot();
    queueMove(point);
  }

  function onPointerDown(event) {
    if (!state.connected) return;
    if (event.pointerType === "touch") {
      if (state.stripPointerId !== null) {
        event.preventDefault();
        return;
      }
      const strip = scrollStripAtPoint(event);
      if (strip) {
        beginScrollStrip(event, strip);
        return;
      }
    }
    if (state.touchpadMode && event.pointerType === "touch") {
      handleTouchpadDown(event);
      return;
    }
    if (event.pointerType === "touch") {
      beginTouchMouse(event);
      return;
    }
    if (event.pointerType === "mouse" && isSideButton(event.button)) {
      beginSideButton(event);
      return;
    }
    if (event.pointerType === "mouse" && (event.button < 0 || event.button > 2)) {
      return;
    }
    event.preventDefault();
    state.lastPointerType = event.pointerType || "mouse";
    if (event.button === 2) {
      state.lastRightButtonAt = performance.now();
    }
    const point = pointFromEvent(event);
    state.lastPoint = point;
    moveDot(event.clientX, event.clientY);
    showDot();
    if (!state.clickSync) return;

    state.activePointers.set(event.pointerId, event.button);
    try {
      pad.setPointerCapture(event.pointerId);
    } catch (_) {
      /* ignore */
    }
    sendButton(point, event.button, "down");
  }

  function releasePointer(event, action) {
    const button = state.activePointers.get(event.pointerId);
    if (button === undefined) return;
    state.activePointers.delete(event.pointerId);
    if (button === 2) {
      state.lastRightButtonAt = performance.now();
    }
    const hasCoordinates =
      Number.isFinite(event.clientX) && Number.isFinite(event.clientY);
    const point = hasCoordinates ? pointFromEvent(event) : state.lastPoint;
    sendButton(point, button, action);
    try {
      if (pad.hasPointerCapture?.(event.pointerId)) {
        pad.releasePointerCapture(event.pointerId);
      }
    } catch (_) {
      /* ignore */
    }
  }

  function flashRightClick() {
    window.clearTimeout(state.rightClickTimer);
    rightClickBtn.classList.add("is-fired");
    rightClickLabel.textContent = "已右键";
    state.rightClickTimer = window.setTimeout(() => {
      rightClickBtn.classList.remove("is-fired");
      rightClickLabel.textContent = "右键";
    }, 420);
  }

  function fireRightClick(point = state.lastPoint) {
    if (!state.connected) return false;
    if (state.touchpadMode) {
      sendButtonAtCursor(2, "down");
      sendButtonAtCursor(2, "up");
    } else {
      const target = {
        x: clamp(point.x, 0, 1),
        y: clamp(point.y, 0, 1),
      };
      state.pending = null;
      sendButton(target, 2, "down");
      sendButton(target, 2, "up");
    }
    state.lastRightButtonAt = performance.now();
    flashRightClick();
    return true;
  }

  function onContextMenu(event) {
    event.preventDefault();
    if (!state.connected) return;
    if (!state.clickSync) return;
    if (state.lastPointerType !== "mouse") return;

    // Some mobile browsers only surface a mouse right-click as contextmenu.
    // If pointerdown/up already handled it, don't click a second time.
    if (performance.now() - state.lastRightButtonAt < 800) return;

    const hasCoordinates =
      Number.isFinite(event.clientX) && Number.isFinite(event.clientY);
    const point = hasCoordinates ? pointFromEvent(event) : state.lastPoint;
    if (hasCoordinates) {
      state.lastPoint = point;
      moveDot(event.clientX, event.clientY);
      showDot();
    }
    fireRightClick(point);
  }

  function onPointerUp(event) {
    if (!state.connected) return;
    if (event.pointerId === state.stripPointerId) {
      resetScrollStrip(event);
      return;
    }
    if (event.pointerType === "touch" && state.stripPointerId !== null) return;
    if (state.touchpadMode && event.pointerType === "touch") {
      handleTouchpadUp(event);
      return;
    }
    if (event.pointerType === "touch") {
      event.preventDefault();
      endTouchMouse(event);
      return;
    }
    if (isSideButton(event.button)) {
      event.preventDefault();
      endSideButton(event);
      return;
    }
    if (!state.activePointers.has(event.pointerId)) return;
    event.preventDefault();
    releasePointer(event, "up");
  }

  function onPointerCancel(event) {
    if (event.pointerId === state.stripPointerId) {
      resetScrollStrip(event);
      return;
    }
    if (event.pointerType === "touch" && state.stripPointerId !== null) return;
    if (state.touchpadMode && event.pointerType === "touch") {
      handleTouchpadCancel(event);
      return;
    }
    if (event.pointerType === "touch") {
      cancelTouchMouse(event);
      return;
    }
    releaseAllSideButtons();
    if (!state.activePointers.has(event.pointerId)) return;
    releasePointer(event, "up");
  }

  function onMouseDown(event) {
    if (!state.connected || !isSideButton(event.button)) return;
    beginSideButton(event);
  }

  function onMouseUp(event) {
    if (!state.connected || !isSideButton(event.button)) return;
    event.preventDefault();
    endSideButton(event);
  }

  function onAuxClick(event) {
    event.preventDefault();
    if (!state.connected || !isSideButton(event.button)) return;
    const hasCoordinates =
      Number.isFinite(event.clientX) && Number.isFinite(event.clientY);
    const point = hasCoordinates ? pointFromEvent(event) : state.lastPoint;
    if (hasCoordinates) {
      state.lastPoint = point;
      moveDot(event.clientX, event.clientY);
      showDot();
    }
    if (state.sideButtons.has(event.button)) {
      releaseSideButton(event.button, point);
      return;
    }

    // Some browsers surface side buttons only as auxclick. If no down was
    // observed, send a complete click once.
    const lastHandled = state.sideHandledAt.get(event.button) || 0;
    if (state.clickSync && performance.now() - lastHandled > 800) {
      state.sideHandledAt.set(event.button, performance.now());
      sendButton(point, event.button, "down");
      sendButton(point, event.button, "up");
      flashSideButton(event.button);
    }
  }

  function onWheel(event) {
    if (!state.connected) return;
    event.preventDefault();
    if (!state.clickSync) return;
    const point = pointFromEvent(event);
    const unit = event.deltaMode === 1 ? 40 : event.deltaMode === 2 ? 800 : 1;
    const dx = event.deltaX * unit;
    const dy = event.deltaY * unit;
    const horizontal = Math.abs(dx) > Math.abs(dy);
    const raw = horizontal ? dx : dy;
    if (!raw) return;
    const directed = horizontal ? raw : -raw;
    let steps = Math.round(directed / 100);
    if (steps === 0) steps = directed > 0 ? 1 : -1;
    steps = clamp(steps, -5, 5);
    state.pending = null;
    send(
      {
        type: "wheel",
        x: round4(point.x),
        y: round4(point.y),
        delta: steps * 120,
        horizontal,
      },
      true
    );
  }

  async function toggleFullscreen() {
    if (document.fullscreenElement) {
      exitFullscreen();
      return;
    }
    await enterFullscreen();
    refreshRect();
  }

  function updateFullscreenButton() {
    const active = Boolean(document.fullscreenElement);
    fsBtn.querySelector("span").textContent = active ? "⤡" : "⛶";
    const label = fsBtn.querySelector(".fs-text");
    if (label) label.textContent = active ? "退出全屏" : "全屏";
    fsBtn.setAttribute("aria-label", active ? "退出全屏" : "进入全屏");
    fsBtn.title = active ? "退出全屏" : "进入全屏";
    refreshRect();
  }

  function onViewportChange() {
    syncConsoleLayout();
    if (state.connected) scheduleHello();
  }

  // ------------------------------------------------------------------ wire

  connectBtn.addEventListener("click", () => {
    prewarmWakeVideo();
    connect();
  });
  disconnectBtn.addEventListener("click", disconnect);
  configBtn.addEventListener("click", () => {
    if (configLayer.hidden) openConfig();
    else closeConfig();
  });
  configCloseBtn.addEventListener("click", () => closeConfig());
  configLayer.addEventListener("pointerdown", (event) => {
    if (event.target === configLayer) closeConfig();
  });
  oskBtn.addEventListener("click", (event) => {
    event.preventDefault();
    setOskOpen(osk.hidden);
  });
  oskCloseBtn.addEventListener("click", (event) => {
    event.preventDefault();
    setOskOpen(false);
  });
  oskKeys.addEventListener("click", onOskKeyClick);
  osk.addEventListener("pointerdown", onOskTouchStart, true);
  osk.addEventListener("pointermove", onOskTouchMove, true);
  osk.addEventListener("pointerup", onOskTouchEnd, true);
  osk.addEventListener("pointercancel", onOskTouchCancel, true);
  osk.addEventListener("click", onOskClickCapture, true);
  clickToggle.addEventListener("click", toggleClickSync);
  keepAwakeToggle.addEventListener("click", toggleKeepAwake);
  wakeVideo.addEventListener("play", () => {
    state.wakeVideoActive = true;
  });
  wakeVideo.addEventListener("pause", () => {
    state.wakeVideoActive = false;
    if (wakeKeepAliveWanted() && !state.wakeLock) {
      state.wakeGestureRetry = true;
    }
  });
  wakeVideo.addEventListener("error", () => {
    state.wakeVideoActive = false;
  });
  fsBtn.addEventListener("click", toggleFullscreen);
  keyboardBtn.addEventListener("click", (event) => {
    event.preventDefault();
    toggleKeyboard();
  });
  rightClickBtn.addEventListener("click", (event) => {
    event.preventDefault();
    fireRightClick();
  });
  rightClickBtn.addEventListener("contextmenu", (event) => event.preventDefault());
  backButton.addEventListener("click", (event) => {
    event.preventDefault();
    fireSideButton(3);
  });
  forwardButton.addEventListener("click", (event) => {
    event.preventDefault();
    fireSideButton(4);
  });
  touchpadBtn.addEventListener("click", (event) => {
    event.preventDefault();
    toggleTouchpadMode();
  });
  wheelDirBtn.addEventListener("click", (event) => {
    event.preventDefault();
    toggleWheelDirection();
  });
  touchpadSpeedBtn.addEventListener("click", (event) => {
    event.preventDefault();
    cycleTouchpadSpeed();
  });
  reconnectNowBtn.addEventListener("click", retryReconnectNow);
  reconnectCancelBtn.addEventListener("click", cancelAutoReconnect);

  window.addEventListener("keydown", onConfigKeyDown, true);
  window.addEventListener("keydown", onKeyboardDown, true);
  window.addEventListener("keyup", onKeyboardUp, true);
  for (const type of [
    "pointerdown",
    "pointerup",
    "mousedown",
    "mouseup",
    "click",
    "dblclick",
    "auxclick",
    "contextmenu",
    "wheel",
  ]) {
    window.addEventListener(type, onMouseCapture, true);
  }
  window.addEventListener("blur", () => {
    releaseAllSideButtons();
    if (state.keyboardActive) {
      state.keyboardDesired = false;
      setKeyboardActive(false);
    }
  });
  document.addEventListener("pointerdown", () => {
    if (state.wakeGestureRetry) {
      state.wakeGestureRetry = false;
      activateWakeLock();
    }
    if (!state.keyboardActive) return;
    window.setTimeout(focusKeyboardSink, 0);
  }, true);

  pad.addEventListener("pointermove", onPointerMove);
  pad.addEventListener("pointerdown", onPointerDown);
  pad.addEventListener("pointerup", onPointerUp);
  pad.addEventListener("pointercancel", onPointerCancel);
  pad.addEventListener("mousedown", onMouseDown);
  pad.addEventListener("mouseup", onMouseUp);
  pad.addEventListener("lostpointercapture", (event) => {
    if (event.pointerId === state.stripPointerId) {
      resetScrollStrip(null, false);
      return;
    }
    if (state.touchpadMode && state.touchpadGesture.touches.has(event.pointerId)) {
      resetTouchpadGesture();
      return;
    }
    if (event.pointerType === "touch" && state.touchMouseGesture.touches.has(event.pointerId)) {
      cancelTouchMouse(event);
      return;
    }
    if (state.activePointers.has(event.pointerId)) {
      releasePointer(event, "up");
    }
  });
  pad.addEventListener("pointerleave", () => {
    if (state.activePointers.size === 0 && state.touchMouseGesture.touches.size === 0) {
      hideDot();
    }
  });
  pad.addEventListener("contextmenu", onContextMenu);
  pad.addEventListener("auxclick", onAuxClick);
  pad.addEventListener("wheel", onWheel, { passive: false });

  window.addEventListener("resize", onViewportChange);
  if (window.ResizeObserver) {
    const resizeObserver = new ResizeObserver(syncConsoleLayout);
    resizeObserver.observe(hud);
    resizeObserver.observe(osk);
  }
  window.addEventListener("orientationchange", () => {
    window.setTimeout(onViewportChange, 250);
  });
  window.visualViewport?.addEventListener("resize", onViewportChange);
  document.addEventListener("fullscreenchange", () => {
    updateFullscreenButton();
    syncConsoleLayout();
    if (document.fullscreenElement) {
      lockLandscape();
    } else {
      unlockOrientation();
      state.keyboardDesired = false;
      setKeyboardActive(false, true);
    }
  });
  document.addEventListener("visibilitychange", () => {
    if (document.visibilityState === "hidden") {
      releaseWakeLock();
      releaseAllSideButtons();
      state.keyboardDesired = false;
      setKeyboardActive(false, true);
      return;
    }
    if (state.connected) {
      activateWakeLock();
      sendHello();
    }
  });
  window.addEventListener("beforeunload", () => {
    if (state.keyboardActive) {
      send({ type: "key_reset" }, true);
    }
    state.ws?.close();
  });

  updateClickToggle();
  updateWakeLockUi();
  updateTouchpadUi();
  updateFullscreenButton();
  buildOnScreenKeyboard();
  updateOskLabels();
  updateOskToggle();
  syncConsoleLayout();
  renderMouseMonitor();
  loadInfo();

  if (!window.isSecureContext) {
    specTransport.textContent = "WebSocket";
  }
})();
