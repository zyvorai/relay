// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React, {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
} from 'react';
import { Appearance } from 'react-native';
import { api } from '../api/client';
import { clearStoredSession, jwtExpiryMs, loadStoredSession, saveStoredSession } from '../utils/sessionStorage';
import { loadStoredTheme, saveStoredTheme } from '../utils/themeStorage';
import { DARK, LIGHT, SHADOW } from '../theme';

const AppContext = createContext(null);

function initialThemeMode() {
  return loadStoredTheme() || Appearance.getColorScheme() || 'light';
}

function restoreSession() {
  const stored = loadStoredSession();
  if (!stored?.token || !stored?.user) return null;
  if (stored.apiURL && stored.apiURL !== api.baseURL) return null; // token was issued for a different backend
  const expMs = jwtExpiryMs(stored.token);
  if (expMs && expMs < Date.now()) {
    clearStoredSession();
    return null;
  }
  api.setToken(stored.token);
  return { ...stored.user, token: stored.token };
}

export function AppProvider({ children }) {
  const [session, setSession] = useState(restoreSession);
  const [mode, setMode] = useState(initialThemeMode);
  const [screen, setScreen] = useState('dashboard');
  const [eventFilter, setEventFilter] = useState('all');
  const [selectedEvent, setSelectedEvent] = useState(null);
  const [dashboard, setDashboard] = useState(null);
  const [events, setEvents] = useState([]);
  const [policies, setPolicies] = useState([]);
  const [scenarios, setScenarios] = useState([]);
  const [providers, setProviders] = useState([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [toast, setToast] = useState(null);
  // Transient confirmation feedback (Toast in UI.js), distinct from `error`
  // above (persistent, dismiss-required). A fresh id each call re-triggers
  // the toast's auto-dismiss timer even if the same message repeats.
  const showToast = useCallback((message, tone = 'green') => {
    setToast({ message, tone, id: `${Date.now()}-${Math.random()}` });
  }, []);
  const [ready, setReady] = useState({ status: 'unknown' });
  const [live, setLive] = useState('off');
  const [oidc, setOidc] = useState(null);
  const [apiURL, setApiURL] = useState(api.baseURL);
  const pollRef = useRef(null);
  const streamRef = useRef(null);

  const toggleTheme = useCallback(() => {
    setMode((m) => {
      const next = m === 'dark' ? 'light' : 'dark';
      saveStoredTheme(next);
      return next;
    });
  }, []);
  const C = mode === 'dark' ? DARK : LIGHT;

  const applyBase = useCallback((url) => {
    const next = (url || '').trim() || api.baseURL;
    api.setBaseURL(next);
    setApiURL(api.baseURL);
  }, []);

  const login = useCallback(async (username, password) => {
    setLoading(true);
    setError('');
    try {
      const x = await api.login(username, password);
      api.setToken(x.token);
      setSession({ ...x.user, token: x.token });
      saveStoredSession({ user: x.user, token: x.token, apiURL: api.baseURL });
      return true;
    } catch (e) {
      setError(e.message);
      return false;
    } finally {
      setLoading(false);
    }
  }, []);

  const loginOidc = useCallback(async (idToken) => {
    setLoading(true);
    setError('');
    try {
      const x = await api.oidcExchange(idToken);
      api.setToken(x.token);
      setSession({ ...x.user, token: x.token });
      saveStoredSession({ user: x.user, token: x.token, apiURL: api.baseURL });
      return true;
    } catch (e) {
      setError(e.message);
      return false;
    } finally {
      setLoading(false);
    }
  }, []);

  const loginOidcCode = useCallback(async (code, codeVerifier, redirectUri) => {
    setLoading(true);
    setError('');
    try {
      const x = await api.oidcCallback(code, codeVerifier, redirectUri);
      api.setToken(x.token);
      setSession({ ...x.user, token: x.token });
      saveStoredSession({ user: x.user, token: x.token, apiURL: api.baseURL });
      return true;
    } catch (e) {
      setError(e.message);
      return false;
    } finally {
      setLoading(false);
    }
  }, []);

  const startOidcBrowser = useCallback(async () => {
    setError('');
    if (!oidc?.enabled || !oidc?.authorization_endpoint) {
      setError('OIDC browser login requires IdP discovery (authorization_endpoint). Set RELAY_OIDC_* and redirect URI.');
      return false;
    }
    try {
      const { createPkce, buildAuthorizeUrl, defaultRedirectUri, stashPkce } = await import('../auth/oidcBrowser');
      const redirectUri = defaultRedirectUri(oidc.redirect_uri);
      const pkce = await createPkce();
      const state = Math.random().toString(36).slice(2);
      stashPkce({ ...pkce, state, redirectUri });
      const url = buildAuthorizeUrl(oidc, {
        redirectUri,
        state,
        challenge: pkce.challenge,
        method: pkce.method,
      });
      if (typeof window !== 'undefined') {
        window.location.assign(url);
        return true;
      }
      setError('Browser redirect requires web runtime; paste an ID token on native.');
      return false;
    } catch (e) {
      setError(e.message || String(e));
      return false;
    }
  }, [oidc]);

  const logout = useCallback(() => {
    api.setToken('');
    clearStoredSession();
    setSession(null);
    setScreen('dashboard');
    setSelectedEvent(null);
    setDashboard(null);
    setEvents([]);
    setPolicies([]);
    setScenarios([]);
    setLive('off');
  }, []);

  const refresh = useCallback(async () => {
    if (!session) return;
    try {
      const [d, ev, po, sc, pr] = await Promise.all([
        api.dashboard(),
        api.events(),
        api.policies(),
        api.scenarios(),
        api.providers(),
      ]);
      setDashboard(d);
      setEvents(ev.items || []);
      setPolicies(po.items || []);
      setScenarios(sc.items || []);
      setProviders(pr.items || []);
      setError('');
    } catch (e) {
      if (e.status === 401) {
        // Restored (or expired) token the server no longer accepts —
        // drop back to login instead of leaving a broken, half-loaded shell.
        logout();
        setError('Session expired — please sign in again.');
        return;
      }
      setError(e.message);
    }
  }, [session, logout]);

  const pingReady = useCallback(async () => {
    try {
      const r = await api.readyz();
      setReady(r);
    } catch (e) {
      setReady({ status: 'unready', error: e.message });
    }
  }, []);

  const openEvent = useCallback(async (id) => {
    try {
      setLoading(true);
      const x = await api.event(id);
      setSelectedEvent(x);
      setScreen('event-detail');
    } catch (e) {
      setError(e.message);
    } finally {
      setLoading(false);
    }
  }, []);

  const ack = useCallback(
    async (id, decision, note) => {
      try {
        setLoading(true);
        const n =
          note ||
          (decision === 'approve'
            ? 'Approved from Relay console'
            : decision === 'reject'
              ? 'Rejected from Relay console'
              : 'Acknowledged from Relay console');
        await api.ack(id, decision, n);
        await refresh();
        await openEvent(id);
        showToast(
          decision === 'approve' ? 'Approved — action executing' : decision === 'reject' ? 'Rejected' : 'Acknowledged',
          decision === 'reject' ? 'red' : 'green',
        );
      } catch (e) {
        setError(e.message);
      } finally {
        setLoading(false);
      }
    },
    [refresh, openEvent],
  );

  const execute = useCallback(
    async (id) => {
      try {
        setLoading(true);
        await api.action(id);
        await refresh();
        await openEvent(id);
        showToast('Action executed', 'green');
      } catch (e) {
        setError(e.message);
      } finally {
        setLoading(false);
      }
    },
    [refresh, openEvent],
  );

  const simulate = useCallback(
    async (name) => {
      try {
        setLoading(true);
        const x = await api.simulate(name);
        await refresh();
        if (x?.event?.id) await openEvent(x.event.id);
        showToast(`Scenario triggered: ${name}`, 'blue');
        return x;
      } catch (e) {
        setError(e.message);
      } finally {
        setLoading(false);
      }
    },
    [refresh, openEvent],
  );

  const createEvent = useCallback(
    async (body) => {
      try {
        setLoading(true);
        const x = await api.createEvent(body);
        await refresh();
        if (x?.event?.id) await openEvent(x.event.id);
        return x;
      } catch (e) {
        setError(e.message);
      } finally {
        setLoading(false);
      }
    },
    [refresh, openEvent],
  );

  const putPolicy = useCallback(
    async (policy) => {
      try {
        setLoading(true);
        const x = await api.putPolicy(policy);
        await refresh();
        return x;
      } catch (e) {
        setError(e.message);
        throw e;
      } finally {
        setLoading(false);
      }
    },
    [refresh],
  );

  const putScenario = useCallback(
    async (scenario) => {
      try {
        setLoading(true);
        const x = await api.putScenario(scenario);
        await refresh();
        return x;
      } catch (e) {
        setError(e.message);
        throw e;
      } finally {
        setLoading(false);
      }
    },
    [refresh],
  );

  const deleteScenario = useCallback(
    async (id) => {
      try {
        setLoading(true);
        await api.deleteScenario(id);
        await refresh();
      } catch (e) {
        setError(e.message);
        throw e;
      } finally {
        setLoading(false);
      }
    },
    [refresh],
  );

  const goEvents = useCallback((filter = 'all') => {
    setEventFilter(filter);
    setScreen('events');
  }, []);

  useEffect(() => {
    api.oidcConfig().then(setOidc).catch(() => setOidc(null));
    pingReady();
  }, [pingReady, apiURL]);

  // Complete OIDC browser redirect (authorization code + PKCE) after IdP return.
  useEffect(() => {
    if (session || !oidc?.enabled) return;
    let cancelled = false;
    (async () => {
      const { readAuthCodeFromLocation, takePkce } = await import('../auth/oidcBrowser');
      const auth = readAuthCodeFromLocation();
      if (!auth || cancelled) return;
      if (auth.error) {
        setError(auth.error_description || auth.error);
        return;
      }
      const pkce = takePkce();
      if (!pkce?.verifier) {
        setError('OIDC return missing PKCE state — start Sign in with IdP again.');
        return;
      }
      if (pkce.state && auth.state && pkce.state !== auth.state) {
        setError('OIDC state mismatch');
        return;
      }
      const ok = await loginOidcCode(auth.code, pkce.verifier, pkce.redirectUri);
      if (ok && typeof window !== 'undefined') {
        window.history.replaceState({}, '', window.location.pathname || '/');
      }
    })().catch((e) => {
      if (!cancelled) setError(e.message || String(e));
    });
    return () => {
      cancelled = true;
    };
  }, [oidc, session, loginOidcCode]);

  useEffect(() => {
    if (!session) return;
    refresh();
    pingReady();
    const readyTimer = setInterval(pingReady, 10000);

    const startPoll = (ms) => {
      clearInterval(pollRef.current);
      pollRef.current = setInterval(refresh, ms);
    };

    streamRef.current?.();
    streamRef.current = api.openStream(
      () => {
        refresh();
      },
      (status) => {
        setLive(status);
        if (status === 'live') startPoll(15000);
        else if (status === 'poll' || status === 'reconnect') startPoll(3000);
        else startPoll(3000);
      },
    );

    return () => {
      clearInterval(readyTimer);
      clearInterval(pollRef.current);
      streamRef.current?.();
      streamRef.current = null;
    };
  }, [session, refresh, pingReady]);

  const attention = useMemo(() => {
    const ack = dashboard?.awaiting_ack || 0;
    const esc = dashboard?.escalated || 0;
    const dlq = dashboard?.dlq || 0;
    return { ack, esc, dlq, total: ack + esc + dlq };
  }, [dashboard]);

  const isAdmin = session?.role === 'admin';
  const needsOnboarding = isAdmin && policies.length === 0 && scenarios.length === 0;

  const value = useMemo(
    () => ({
      api,
      session,
      mode,
      toggleTheme,
      C,
      SHADOW,
      screen,
      setScreen,
      eventFilter,
      setEventFilter,
      selectedEvent,
      setSelectedEvent,
      dashboard,
      events,
      policies,
      scenarios,
      providers,
      loading,
      error,
      setError,
      toast,
      showToast,
      ready,
      live,
      oidc,
      apiURL,
      applyBase,
      attention,
      isAdmin,
      needsOnboarding,
      login,
      loginOidc,
      loginOidcCode,
      startOidcBrowser,
      logout,
      refresh,
      openEvent,
      ack,
      execute,
      simulate,
      createEvent,
      putPolicy,
      putScenario,
      deleteScenario,
      goEvents,
    }),
    [
      session,
      mode,
      toggleTheme,
      C,
      screen,
      eventFilter,
      selectedEvent,
      dashboard,
      events,
      policies,
      scenarios,
      providers,
      loading,
      error,
      toast,
      ready,
      live,
      oidc,
      apiURL,
      attention,
      isAdmin,
      needsOnboarding,
      applyBase,
      login,
      loginOidc,
      loginOidcCode,
      startOidcBrowser,
      logout,
      refresh,
      openEvent,
      ack,
      execute,
      simulate,
      createEvent,
      putPolicy,
      putScenario,
      deleteScenario,
      goEvents,
    ],
  );

  return <AppContext.Provider value={value}>{children}</AppContext.Provider>;
}

export function useApp() {
  return useContext(AppContext);
}
