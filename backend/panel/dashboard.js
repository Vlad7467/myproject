// DarkNexus Dashboard Frontend
async function fetchAPI(endpoint, options = {}) {
    const token = localStorage.getItem('token');
    const headers = {
        'Authorization': `Bearer ${token}`,
        'Content-Type': 'application/json',
        ...options.headers
    };
    const response = await fetch(`/api${endpoint}`, { ...options, headers });
    if (!response.ok) throw new Error(await response.text());
    return response.json();
}

async function login(wallet) {
    const formData = new URLSearchParams();
    formData.append('wallet', wallet);
    const resp = await fetch('/api/login', { method: 'POST', body: formData });
    const data = await resp.json();
    localStorage.setItem('token', data.token);
    loadDashboard();
}

async function loadDashboard() {
    const stats = await fetchAPI('/vpn/stats');
    document.getElementById('stats').innerText = JSON.stringify(stats, null, 2);
}

async function createVPNUser() {
    const result = await fetchAPI('/vpn/user', { method: 'POST' });
    alert('User created: ' + JSON.stringify(result));
}

async function deployOnion() {
    const result = await fetchAPI('/proxy/onion', { method: 'POST' });
    alert('Onion deployed: ' + result.onion);
}

// Simple HTML bindings (assuming page has buttons with these IDs)
document.getElementById('loginBtn').onclick = () => login(document.getElementById('wallet').value);
document.getElementById('createVPN').onclick = createVPNUser;
document.getElementById('deployOnion').onclick = deployOnion;
