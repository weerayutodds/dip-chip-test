import { ref, onMounted, onUnmounted } from 'vue';

const AGENT_BASE = 'http://localhost:3000';
const AGENT_WS   = 'ws://localhost:3000';

export function useCardReader() {
  const cardData      = ref(null);
  const loading       = ref(false);
  const error         = ref(null);
  const agentStatus   = ref({ readerConnected: false, cardPresent: false });
  const wsConnected   = ref(false);

  let ws = null;
  let healthInterval = null;

  // ── Health polling ──────────────────────────────────────────────────────────
  async function pollHealth() {
    try {
      const res = await fetch(`${AGENT_BASE}/health`);
      if (res.ok) {
        agentStatus.value = await res.json();
      }
    } catch {
      agentStatus.value = { readerConnected: false, cardPresent: false };
    }
  }

  // ── WebSocket ───────────────────────────────────────────────────────────────
  function connectWs() {
    if (ws) return;

    ws = new WebSocket(AGENT_WS);

    ws.onopen = () => {
      wsConnected.value = true;
      error.value = null;
    };

    ws.onclose = () => {
      wsConnected.value = false;
      ws = null;
      // Reconnect after 3 seconds
      setTimeout(connectWs, 3000);
    };

    ws.onerror = () => {
      wsConnected.value = false;
    };

    ws.onmessage = (evt) => {
      try {
        const msg = JSON.parse(evt.data);
        handleWsEvent(msg);
      } catch {
        // ignore malformed messages
      }
    };
  }

  function handleWsEvent(msg) {
    switch (msg.event) {
      case 'card_inserted':
        loading.value = true;
        error.value   = null;
        cardData.value = null;
        break;
      case 'card_data':
        loading.value  = false;
        cardData.value = msg.data;
        break;
      case 'card_removed':
        loading.value  = false;
        cardData.value = null;
        break;
      case 'card_error':
        loading.value = false;
        error.value   = msg.error || 'Failed to read card';
        break;
    }
  }

  // ── Manual read ─────────────────────────────────────────────────────────────
  async function readCard() {
    loading.value  = true;
    error.value    = null;
    cardData.value = null;

    try {
      const res = await fetch(`${AGENT_BASE}/card/read`, { method: 'POST' });
      const body = await res.json();

      if (!res.ok || !body.success) {
        throw new Error(body.error || 'Unknown error');
      }
      cardData.value = body.data;
    } catch (err) {
      error.value = err.message;
    } finally {
      loading.value = false;
    }
  }

  // ── Lifecycle ───────────────────────────────────────────────────────────────
  onMounted(() => {
    connectWs();
    pollHealth();
    healthInterval = setInterval(pollHealth, 5000);
  });

  onUnmounted(() => {
    if (ws) { ws.close(); ws = null; }
    clearInterval(healthInterval);
  });

  return { cardData, loading, error, agentStatus, wsConnected, readCard };
}
