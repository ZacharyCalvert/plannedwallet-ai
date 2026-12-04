export type UnauthView = 'intro' | 'signin' | 'create';

export const SKIP_INTRO_STORAGE_KEY = 'pw_skip_intro';

export interface ResolveInitialUnauthViewInput {
  search: string;
  hasSkipIntroFlag: boolean;
  readOnly?: boolean;
  hasSessionNotice?: boolean;
}

/**
 * Resolves the initial unauthenticated view using CDN-safe query parameters
 * (`?view=login`, `?view=signup`, `?view=intro` / `?intro=1`) combined with
 * a non-identifying HTML5 localStorage flag (`pw_skip_intro`). Zero cookies.
 */
export function resolveInitialUnauthView(input: ResolveInitialUnauthViewInput): UnauthView {
  const params = new URLSearchParams(input.search || '');
  const rawView = (params.get('view') || '').trim().toLowerCase();
  const forceIntro = (params.get('intro') || '').trim().toLowerCase();

  if (rawView === 'intro' || forceIntro === '1' || forceIntro === 'true') {
    return 'intro';
  }
  if (rawView === 'login' || rawView === 'signin') {
    return 'signin';
  }
  if (rawView === 'signup' || rawView === 'create' || rawView === 'get-started') {
    return input.readOnly ? 'signin' : 'create';
  }
  if (input.hasSessionNotice || input.hasSkipIntroFlag) {
    return 'signin';
  }
  return 'intro';
}

export function shouldShowLoginBookmarkHint(hasSkipIntroFlag: boolean): boolean {
  return !hasSkipIntroFlag;
}

export function readSkipIntroFlag(): boolean {
  if (typeof window === 'undefined') return false;
  try {
    return window.localStorage.getItem(SKIP_INTRO_STORAGE_KEY) === '1';
  } catch {
    return false;
  }
}

export function markSkipIntroFlag(): void {
  if (typeof window === 'undefined') return;
  try {
    window.localStorage.setItem(SKIP_INTRO_STORAGE_KEY, '1');
  } catch {
    // Ignore storage errors in restricted/private browser contexts
  }
}

export function syncUnauthViewUrl(view: UnauthView): void {
  if (typeof window === 'undefined' || !window.history?.replaceState) return;
  try {
    const url = new URL(window.location.href);
    url.searchParams.delete('intro');
    if (view === 'signin') {
      url.searchParams.set('view', 'login');
    } else if (view === 'create') {
      url.searchParams.set('view', 'signup');
    } else {
      url.searchParams.delete('view');
    }
    const nextUrl = `${url.pathname}${url.search}${url.hash}`;
    window.history.replaceState(null, '', nextUrl);
  } catch {
    // Ignore history API errors in non-standard environments
  }
}
