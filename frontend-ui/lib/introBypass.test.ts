import test from 'node:test';
import assert from 'node:assert/strict';
import { resolveInitialUnauthView, shouldShowLoginBookmarkHint } from './introBypass.ts';

test('shows intro for first-time visitor with bare URL and no storage flag', () => {
  assert.equal(
    resolveInitialUnauthView({ search: '', hasSkipIntroFlag: false }),
    'intro'
  );
});

test('bypasses intro to signin when localStorage skip flag is present', () => {
  assert.equal(
    resolveInitialUnauthView({ search: '', hasSkipIntroFlag: true }),
    'signin'
  );
});

test('explicit ?view=intro or ?intro=1 overrides localStorage skip flag', () => {
  assert.equal(
    resolveInitialUnauthView({ search: '?view=intro', hasSkipIntroFlag: true }),
    'intro'
  );
  assert.equal(
    resolveInitialUnauthView({ search: '?intro=1', hasSkipIntroFlag: true }),
    'intro'
  );
});

test('explicit ?view=login and ?view=signup bypass intro even without storage flag', () => {
  assert.equal(
    resolveInitialUnauthView({ search: '?view=login', hasSkipIntroFlag: false }),
    'signin'
  );
  assert.equal(
    resolveInitialUnauthView({ search: '?view=signup', hasSkipIntroFlag: false }),
    'create'
  );
  assert.equal(
    resolveInitialUnauthView({ search: '?view=get-started', hasSkipIntroFlag: false }),
    'create'
  );
});

test('falls back from signup to signin when backend is in read-only mode', () => {
  assert.equal(
    resolveInitialUnauthView({ search: '?view=signup', hasSkipIntroFlag: false, readOnly: true }),
    'signin'
  );
});

test('stays on signin when a session expiration or deletion notice is present', () => {
  assert.equal(
    resolveInitialUnauthView({ search: '', hasSkipIntroFlag: false, hasSessionNotice: true }),
    'signin'
  );
});

test('hides login bookmark hint once localStorage skip-intro flag is set', () => {
  assert.equal(shouldShowLoginBookmarkHint(false), true);
  assert.equal(shouldShowLoginBookmarkHint(true), false);
});
