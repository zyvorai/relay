// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

import React, {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
} from 'react';
import { api } from '../api/client';
import { clearStoredSession, jwtExpiryMs, loadStoredSession, saveStoredSession } from '../utils/sessionStorage';
import { loadStoredTheme, saveStoredTheme } from '../utils/themeStorage';
import { DARK, LIGHT, SHADOW, syncDocumentTheme } from '../theme';

const AppContext = createContext(null);

function initialThemeMode() {
  return loadStoredTheme() || 'light';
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

// URL <-> screen mapping for reactive history sync (web only). `/events/:id`
// is handled separately since it carries data (the event id), not just a
// screen name.
const SCREEN_PATHS = {
  dashboard: '/',
  events: '/events',
  dlq: '/dlq',
  actions: '/actions',
  categories: '/categories',
  policies: '/policies',
  providers: '/providers',
  simulator: '/simulator',
  settings: '/settings',
  onboarding: '/onboarding',
  tenants: '/tenants',
};
const PATH_SCREENS = Object.fromEntries(Object.entries(SCREEN_PATHS).map(([k, v]) => [v, k]));

function initialScreenFromLocation() {
  if (typeof window === 'undefined') return 'dashboard';
  const path = window.location.pathname;
  if (/^\/events\/.+/.test(path)) return 'events'; // placeholder until the deep-linked event loads
  return PATH_SCREENS[path] || 'dashboard';
}

function initialDeepLinkEventId() {
  if (typeof window === 'undefined') return null;
  const m = window.location.pathname.match(/^\/events\/(.+)$/);
  return m ? decodeURIComponent(m[1]) : null;
}

export function AppProvider({ children }) {
  const [session, setSession] = useState(restoreSession);
  const [mode, setMode] = useState(initialThemeMode);
  const [screen, setScreen] = useState(initialScreenFromLocation);
  const [eventFilter, setEventFilter] = useState('all');
  const [selectedEvent, setSelectedEvent] = useState(null);
  const [dashboard, setDashboard] = useState(null);
  const [events, setEvents] = useState([]);
  const [policies, setPolicies] = useState([]);
  const [categories, setCategories] = useState([]);
  const [scenarios, setScenarios] = useState([]);
  const [tenants, setTenants] = useState([]);
  const [tenantTemplates, setTenantTemplates] = useState([]);
  const [providers, setProviders] = useState([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [toasts, setToasts] = useState([]);
  // Transient confirmation feedback (Toast in UI.js), distinct from `error`
  // above (persistent, dismiss-required). Each call appends rather than
  // replaces, so two actions fired in quick succession both stay readable;
  // each entry removes only itself after its own timer.
  const showToast = useCallback((message, tone = 'green') => {
    const id = `${Date.now()}-${Math.random()}`;
    setToasts((list) => [...list, { message, tone, id }]);
    setTimeout(() => setToasts((list) => list.filter((t) => t.id !== id)), 2800);
  }, []);

  const [confirmDialog, setConfirmDialog] = useState(null);
  const confirmResolveRef = useRef(null);
  // Promise-based confirm step for destructive actions: `if (!(await
  // confirm('Reject event?', '...'))) return;`. Only one confirmation can be
  // pending at a time — a second call while one is open resolves the first
  // as cancelled rather than stacking dialogs.
  const confirm = useCallback((title, message) => {
    confirmResolveRef.current?.(false);
    return new Promise((resolve) => {
      confirmResolveRef.current = resolve;
      setConfirmDialog({ title, message });
    });
  }, []);
  const resolveConfirm = useCallback((result) => {
    confirmResolveRef.current?.(result);
    confirmResolveRef.current = null;
    setConfirmDialog(null);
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
      syncDocumentTheme(next);
      return next;
    });
  }, []);
  const C = mode === 'dark' ? DARK : LIGHT;

  useEffect(() => {
    syncDocumentTheme(mode);
  }, [mode]);

  const applyBase = useCallback((url) => {
    const next = (url || '').trim() || api.baseURL;
    api.setBaseURL(next);
    setApiURL(api.baseURL);
  }, []);

  const login = useCallback(async (username, password, tenant = '') => {
    setLoading(true);
    setError('');
    try {
      const x = await api.login(username, password, tenant);
      api.setToken(x.token);
      setSession({ ...x.user, token: x.token });
      saveStoredSession({ user: x.user, token: x.token, apiURL: api.baseURL });
      if (x.user.role === 'super_admin') setScreen('tenants');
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
      setError('OIDC browser login requires IdP discovery (authorization_endpoint). Set REVATI_OIDC_* and redirect URI.');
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
    // Best-effort server-side revoke (captures the still-live token
    // synchronously, before it's cleared below) — a network hiccup here
    // must never block the local logout that follows.
    api.logout().catch(() => {});
    api.setToken('');
    clearStoredSession();
    setSession(null);
    setScreen('dashboard');
    setSelectedEvent(null);
    setDashboard(null);
    setEvents([]);
    setPolicies([]);
    setScenarios([]);
    setTenants([]);
    setTenantTemplates([]);
    setLive('off');
  }, []);

  const refresh = useCallback(async () => {
    if (!session) return;
    try {
      // A superadmin session isn't scoped to any tenant, so the
      // tenant-scoped endpoints below (dashboard/events/policies/...) are
      // both inapplicable and forbidden for it — it only manages the
      // tenant registry itself.
      if (session.role === 'super_admin') {
        const t = await api.tenants();
        setTenants(t.items || []);
        setTenantTemplates(t.templates || []);
        setError('');
        return;
      }
      const [d, ev, po, cat, sc, pr] = await Promise.all([
        api.dashboard(),
        api.events(),
        api.policies(),
        api.categories(),
        api.scenarios(),
        api.providers(),
      ]);
      setDashboard(d);
      setEvents(ev.items || []);
      setPolicies(po.items || []);
      setCategories(cat.items || []);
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
            ? 'Approved from Revati console'
            : decision === 'reject'
              ? 'Rejected from Revati console'
              : 'Acknowledged from Revati console');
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

  const deletePolicy = useCallback(
    async (id) => {
      try {
        setLoading(true);
        await api.deletePolicy(id);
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

  const putCategory = useCallback(
    async (category) => {
      try {
        setLoading(true);
        const x = await api.putCategory(category);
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

  const deleteCategory = useCallback(
    async (id) => {
      try {
        setLoading(true);
        await api.deleteCategory(id);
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

  const applyCategory = useCallback(
    async (id) => {
      try {
        setLoading(true);
        const x = await api.applyCategory(id);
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

  const purgeCategory = useCallback(
    async (id) => {
      try {
        setLoading(true);
        const x = await api.purgeCategory(id);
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

  const putTenant = useCallback(
    async (tenant) => {
      try {
        setLoading(true);
        const x = await api.putTenant(tenant);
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

  const deleteTenant = useCallback(
    async (id) => {
      try {
        setLoading(true);
        await api.deleteTenant(id);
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

  const purgeTenant = useCallback(
    async (id) => {
      try {
        setLoading(true);
        const x = await api.purgeTenant(id);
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

  const goEvents = useCallback((filter = 'all') => {
    setEventFilter(filter);
    setScreen('events');
  }, []);

  // Resolve a direct /events/:id deep link once signed in. Runs once per
  // sign-in (not on every session change) so it doesn't re-fire and reopen
  // the same event after the user has since navigated elsewhere.
  const deepLinkEventId = useRef(initialDeepLinkEventId()).current;
  const deepLinkConsumed = useRef(false);
  useEffect(() => {
    if (!deepLinkEventId || !session || deepLinkConsumed.current) return;
    deepLinkConsumed.current = true;
    openEvent(deepLinkEventId);
  }, [session, deepLinkEventId, openEvent]);

  // Push the URL to match the current screen (web only). Runs after the
  // deep-link effect above resolves selectedEvent, so a direct /events/:id
  // load is preserved rather than overwritten with /events on first paint.
  useEffect(() => {
    if (typeof window === 'undefined' || !session) return;
    const path =
      screen === 'event-detail' && selectedEvent?.event?.id
        ? `/events/${selectedEvent.event.id}`
        : SCREEN_PATHS[screen] || '/';
    if (window.location.pathname !== path) {
      window.history.pushState({ screen }, '', path);
    }
  }, [screen, selectedEvent, session]);

  // Browser back/forward: parse the new path back into screen/selectedEvent.
  useEffect(() => {
    if (typeof window === 'undefined') return undefined;
    const onPopState = () => {
      const path = window.location.pathname;
      const m = path.match(/^\/events\/(.+)$/);
      if (m) {
        openEvent(decodeURIComponent(m[1]));
        return;
      }
      setScreen(PATH_SCREENS[path] || 'dashboard');
    };
    window.addEventListener('popstate', onPopState);
    return () => window.removeEventListener('popstate', onPopState);
  }, [openEvent]);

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

    // A superadmin session has no tenant and no events:read permission — the
    // event stream is inapplicable, so a light poll of the tenant registry
    // (via refresh()) is all it needs.
    if (session.role === 'super_admin') {
      startPoll(15000);
      return () => {
        clearInterval(readyTimer);
        clearInterval(pollRef.current);
      };
    }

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
  const isSuperAdmin = session?.role === 'super_admin';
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
      categories,
      scenarios,
      tenants,
      tenantTemplates,
      providers,
      loading,
      error,
      setError,
      toasts,
      showToast,
      confirmDialog,
      confirm,
      resolveConfirm,
      ready,
      live,
      oidc,
      apiURL,
      applyBase,
      attention,
      isAdmin,
      isSuperAdmin,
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
      deletePolicy,
      putCategory,
      deleteCategory,
      applyCategory,
      purgeCategory,
      putScenario,
      deleteScenario,
      putTenant,
      deleteTenant,
      purgeTenant,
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
      categories,
      scenarios,
      tenants,
      tenantTemplates,
      providers,
      loading,
      error,
      toasts,
      confirmDialog,
      ready,
      live,
      oidc,
      apiURL,
      attention,
      isAdmin,
      isSuperAdmin,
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
      deletePolicy,
      putCategory,
      deleteCategory,
      applyCategory,
      purgeCategory,
      putScenario,
      deleteScenario,
      putTenant,
      deleteTenant,
      purgeTenant,
      goEvents,
    ],
  );

  return <AppContext.Provider value={value}>{children}</AppContext.Provider>;
}

export function useApp() {
  return useContext(AppContext);
}
