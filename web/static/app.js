async function cidrCalc(){
  const cidr = document.getElementById('cidr').value;
  const res = await fetch(`/api/ip/cidr?cidr=${encodeURIComponent(cidr)}`);
  document.getElementById('cidrOut').textContent = await res.text();
}
async function dnsLookup(){
  const name = document.getElementById('dnsName').value;
  const type = document.getElementById('dnsType').value;
  const res = await fetch(`/api/dns/lookup?name=${encodeURIComponent(name)}&type=${type}`);
  document.getElementById('dnsOut').textContent = await res.text();
}
async function tcpScan(){
  const host = document.getElementById('scanHost').value;
  const ports = document.getElementById('scanPorts').value;
  const res = await fetch(`/api/scan/tcp?host=${encodeURIComponent(host)}&ports=${encodeURIComponent(ports)}`);
  document.getElementById('scanOut').textContent = await res.text();
}
let ws;
(function initWS(){
  ws = new WebSocket(`ws://${location.host}/ws/echo`);
  ws.onmessage = (e)=> { document.getElementById('wsOut').textContent += e.data + "\n"; };
})();
function wsSend(){
  const msg = document.getElementById('wsMsg').value;
  ws.send(msg);
}

// New: Ping
async function netPing(){
  const host = document.getElementById('pingHost').value;
  const count = document.getElementById('pingCount').value || 3;
  const res = await fetch(`/api/net/ping?host=${encodeURIComponent(host)}&count=${encodeURIComponent(count)}`);
  document.getElementById('pingOut').textContent = await res.text();
}

// New: Traceroute
async function netTrace(){
  const host = document.getElementById('traceHost').value;
  const max = document.getElementById('traceMax').value || 20;
  const res = await fetch(`/api/net/traceroute?host=${encodeURIComponent(host)}&max=${encodeURIComponent(max)}`);
  document.getElementById('traceOut').textContent = await res.text();
}

// New: My IP
async function ipMe(){
  const res = await fetch(`/api/ip/me`);
  document.getElementById('ipMeOut').textContent = await res.text();
}

// New: Bandwidth tests
async function bwDownload(){
  const size = +document.getElementById('bwSize').value;
  const out = document.getElementById('bwOut');
  out.textContent = 'Running download test...';
  const t0 = performance.now();
  const res = await fetch(`/api/net/bw/download?size_mb=${size}`, { cache: 'no-store' });
  const buf = await res.arrayBuffer();
  const t1 = performance.now();
  const seconds = (t1 - t0) / 1000;
  const mbit = (buf.byteLength * 8) / 1_000_000 / seconds;
  out.textContent = `Download ${ (buf.byteLength/1024/1024).toFixed(2) } MB in ${seconds.toFixed(2)} s -> ${mbit.toFixed(2)} Mbit/s`;
}

async function bwUpload(){
  const size = +document.getElementById('bwSize').value;
  const out = document.getElementById('bwOut');
  out.textContent = 'Running upload test...';
  const bytes = size * 1024 * 1024;
  const data = new Uint8Array(bytes);
  data.fill(0xAB);
  const t0 = performance.now();
  const res = await fetch(`/api/net/bw/upload`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/octet-stream' },
    body: data,
  });
  const t1 = performance.now();
  let server = {};
  try { server = await res.json(); } catch {}
  const seconds = (t1 - t0) / 1000;
  const mbit = (bytes * 8) / 1_000_000 / seconds;
  out.textContent = `Upload ${ (bytes/1024/1024).toFixed(2) } MB in ${seconds.toFixed(2)} s -> ${mbit.toFixed(2)} Mbit/s\nServer: ${JSON.stringify(server)}`;
}

// Ensure functions are accessible from inline onclick handlers
Object.assign(window, {
  cidrCalc, dnsLookup, tcpScan, wsSend,
  ipMe, netPing, netTrace, bwDownload, bwUpload,
});
