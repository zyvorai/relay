const DEFAULT_URL = typeof process !== 'undefined' && process.env?.EXPO_PUBLIC_RELAY_API_URL ? process.env.EXPO_PUBLIC_RELAY_API_URL : 'http://localhost:8080';
export class RelayAPI {
  constructor(baseURL=DEFAULT_URL) { this.baseURL = baseURL.replace(/\/$/, ''); this.token = ''; }
  setToken(t) { this.token = t || ''; }
  async request(path, options={}) {
    const headers = {'Content-Type':'application/json', ...(options.headers || {})};
    if (this.token) headers.Authorization = `Bearer ${this.token}`;
    const res = await fetch(`${this.baseURL}${path}`, {...options, headers});
    const text = await res.text(); let data = null; try { data = text ? JSON.parse(text) : null; } catch { data = {raw:text}; }
    if (!res.ok) throw new Error(data?.error || `HTTP ${res.status}`); return data;
  }
  login(username,password){return this.request('/v1/auth/login',{method:'POST',body:JSON.stringify({username,password})})}
  dashboard(){return this.request('/v1/dashboard')}
  events(){return this.request('/v1/events?limit=100')}
  event(id){return this.request(`/v1/events/${id}`)}
  ack(id,decision='acknowledge',note=''){return this.request(`/v1/events/${id}/ack`,{method:'POST',body:JSON.stringify({decision,note})})}
  action(id){return this.request(`/v1/events/${id}/actions`,{method:'POST',body:'{}'})}
  policies(){return this.request('/v1/policies')}
  providers(){return this.request('/v1/providers')}
  simulate(scenario){return this.request(`/v1/simulate/${scenario}`,{method:'POST'})}
}
export const api = new RelayAPI();
