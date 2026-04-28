<template>
  <div class="card-reader">
    <!-- Status bar -->
    <div class="status-bar">
      <span class="dot" :class="wsConnected ? 'dot--green' : 'dot--red'" />
      <span>Agent {{ wsConnected ? 'connected' : 'disconnected' }}</span>
      <span class="sep">|</span>
      <span class="dot" :class="agentStatus.readerConnected ? 'dot--green' : 'dot--red'" />
      <span>Reader {{ agentStatus.readerConnected ? 'ready' : 'not found' }}</span>
      <span class="sep">|</span>
      <span class="dot" :class="agentStatus.cardPresent ? 'dot--green' : 'dot--grey'" />
      <span>Card {{ agentStatus.cardPresent ? 'present' : 'absent' }}</span>
    </div>

    <!-- Action button -->
    <button
      class="btn-read"
      :disabled="loading || !agentStatus.readerConnected"
      @click="readCard"
    >
      <span v-if="loading" class="spinner" />
      <span v-else>อ่านบัตรประชาชน</span>
    </button>

    <!-- Error -->
    <div v-if="error" class="alert alert--error">
      <strong>Error:</strong> {{ error }}
      <button class="btn-retry" @click="readCard">Retry</button>
    </div>

    <!-- Card data -->
    <div v-if="cardData" class="card-data">
      <h2>ข้อมูลบัตรประชาชน</h2>
      <table>
        <tbody>
          <tr>
            <th>เลขบัตร (CID)</th>
            <td>{{ cardData.cid }}</td>
          </tr>
          <tr>
            <th>ชื่อ-สกุล (ไทย)</th>
            <td>{{ cardData.firstNameTH }} {{ cardData.lastNameTH }}</td>
          </tr>
          <tr>
            <th>Name (EN)</th>
            <td>{{ cardData.firstNameEN }} {{ cardData.lastNameEN }}</td>
          </tr>
          <tr>
            <th>วันเกิด</th>
            <td>{{ cardData.birthDate }}</td>
          </tr>
          <tr>
            <th>เพศ</th>
            <td>{{ cardData.gender === 'M' ? 'ชาย' : 'หญิง' }}</td>
          </tr>
          <tr v-if="cardData.address">
            <th>ที่อยู่</th>
            <td>{{ formatAddress(cardData.address) }}</td>
          </tr>
          <tr v-if="cardData.issueDate">
            <th>วันออกบัตร</th>
            <td>{{ cardData.issueDate }}</td>
          </tr>
          <tr v-if="cardData.expireDate">
            <th>วันหมดอายุ</th>
            <td>{{ cardData.expireDate }}</td>
          </tr>
        </tbody>
      </table>

      <div class="actions">
        <button class="btn-action btn-action--primary" @click="verifyIdentity">
          ยืนยันตัวตน
        </button>
        <button class="btn-action" @click="createLead">
          สร้าง Lead
        </button>
        <button class="btn-action" @click="loanPrecheck">
          ตรวจสอบสิทธิ์สินเชื่อ
        </button>
      </div>

      <!-- Backend result -->
      <div v-if="backendResult" class="backend-result">
        <pre>{{ JSON.stringify(backendResult, null, 2) }}</pre>
      </div>
      <div v-if="backendError" class="alert alert--error">{{ backendError }}</div>
    </div>

    <!-- Waiting hint when no card -->
    <div v-else-if="!loading && !error" class="hint">
      <p>{{ agentStatus.cardPresent ? 'กำลังอ่านบัตร...' : 'กรุณาวางบัตรประชาชนบนเครื่องอ่าน' }}</p>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue';
import { useCardReader } from '../composables/useCardReader.js';

const { cardData, loading, error, agentStatus, wsConnected, readCard } = useCardReader();

const backendResult = ref(null);
const backendError  = ref(null);

function formatAddress(addr) {
  if (typeof addr === 'string') return addr;
  return [addr.houseNo, addr.district, addr.province].filter(Boolean).join(' ');
}

async function callBackend(path, body) {
  backendResult.value = null;
  backendError.value  = null;
  try {
    const res = await fetch(`/api/v1${path}`, {
      method:  'POST',
      headers: { 'Content-Type': 'application/json' },
      body:    JSON.stringify(body),
    });
    const data = await res.json();
    if (!res.ok) throw new Error(data.error || res.statusText);
    backendResult.value = data;
  } catch (err) {
    backendError.value = err.message;
  }
}

function verifyIdentity() {
  callBackend('/identity/verify', { cardData: cardData.value });
}

function createLead() {
  callBackend('/leads', { cid: cardData.value.cid, product: 'PERSONAL_LOAN' });
}

function loanPrecheck() {
  callBackend('/loan/precheck', { cid: cardData.value.cid, requestedAmount: 0 });
}
</script>

<style scoped>
.card-reader {
  font-family: 'Sarabun', 'Segoe UI', sans-serif;
  max-width: 640px;
  margin: 2rem auto;
  padding: 1.5rem;
  border: 1px solid #ddd;
  border-radius: 8px;
  background: #fff;
}

.status-bar {
  display: flex;
  align-items: center;
  gap: 0.4rem;
  font-size: 0.8rem;
  color: #555;
  margin-bottom: 1.2rem;
}

.sep { color: #ccc; }

.dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  display: inline-block;
}
.dot--green { background: #22c55e; }
.dot--red   { background: #ef4444; }
.dot--grey  { background: #d1d5db; }

.btn-read {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 0.5rem;
  width: 100%;
  padding: 0.75rem 1.5rem;
  font-size: 1.1rem;
  font-weight: 600;
  color: #fff;
  background: #2563eb;
  border: none;
  border-radius: 6px;
  cursor: pointer;
  transition: background 0.2s;
}
.btn-read:hover:not(:disabled) { background: #1d4ed8; }
.btn-read:disabled { background: #93c5fd; cursor: not-allowed; }

.spinner {
  width: 18px;
  height: 18px;
  border: 3px solid rgba(255,255,255,0.4);
  border-top-color: #fff;
  border-radius: 50%;
  animation: spin 0.7s linear infinite;
}
@keyframes spin { to { transform: rotate(360deg); } }

.alert {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  margin-top: 1rem;
  padding: 0.75rem 1rem;
  border-radius: 6px;
  font-size: 0.9rem;
}
.alert--error { background: #fee2e2; color: #b91c1c; border: 1px solid #fca5a5; }

.btn-retry {
  margin-left: auto;
  padding: 0.25rem 0.75rem;
  font-size: 0.8rem;
  border: 1px solid #b91c1c;
  border-radius: 4px;
  background: transparent;
  color: #b91c1c;
  cursor: pointer;
}
.btn-retry:hover { background: #b91c1c; color: #fff; }

.card-data {
  margin-top: 1.5rem;
}
.card-data h2 {
  font-size: 1.1rem;
  margin-bottom: 0.75rem;
  color: #1e3a5f;
}

table {
  width: 100%;
  border-collapse: collapse;
  font-size: 0.9rem;
}
th, td {
  padding: 0.5rem 0.75rem;
  text-align: left;
  border-bottom: 1px solid #f0f0f0;
}
th {
  width: 38%;
  color: #6b7280;
  font-weight: 500;
}

.actions {
  display: flex;
  gap: 0.5rem;
  margin-top: 1.2rem;
  flex-wrap: wrap;
}
.btn-action {
  padding: 0.5rem 1rem;
  font-size: 0.85rem;
  border: 1px solid #2563eb;
  border-radius: 5px;
  background: transparent;
  color: #2563eb;
  cursor: pointer;
  transition: all 0.15s;
}
.btn-action:hover { background: #eff6ff; }
.btn-action--primary { background: #2563eb; color: #fff; }
.btn-action--primary:hover { background: #1d4ed8; }

.backend-result {
  margin-top: 1rem;
  background: #f8fafc;
  border: 1px solid #e2e8f0;
  border-radius: 6px;
  padding: 0.75rem;
  font-size: 0.8rem;
  overflow-x: auto;
}
.backend-result pre { margin: 0; white-space: pre-wrap; }

.hint {
  margin-top: 1.5rem;
  text-align: center;
  color: #9ca3af;
  font-size: 0.95rem;
}
</style>
