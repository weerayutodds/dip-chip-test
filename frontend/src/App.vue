<template>
  <div class="app">
    <header class="app-header">
      <h1>DIP Chip ID Card Reader</h1>
      <p>ระบบอ่านบัตรประชาชนชิพดิจิทัล</p>
    </header>
    <main>
      <CardReader />
    </main>
  </div>
</template>

<script setup>
import CardReader from './components/CardReader.vue';
</script>

<style>
*, *::before, *::after { box-sizing: border-box; margin: 0; padding: 0; }

body {
  background: #f1f5f9;
  min-height: 100vh;
  font-family: 'Sarabun', 'Segoe UI', sans-serif;
}

.app {
  max-width: 700px;
  margin: 0 auto;
  padding: 1rem;
}

.app-header {
  text-align: center;
  padding: 2rem 0 1rem;
}
.app-header h1 {
  font-size: 1.6rem;
  color: #1e3a5f;
}
.app-header p {
  color: #64748b;
  margin-top: 0.25rem;
  font-size: 0.9rem;
}
</style>
