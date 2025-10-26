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
