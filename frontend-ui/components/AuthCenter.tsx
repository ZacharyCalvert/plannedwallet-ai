'use client';

import { useEffect, useState } from 'react';
import { readSkipIntroFlag, shouldShowLoginBookmarkHint } from '../lib/introBypass';
import { SignInForm } from './SignInForm';
import { CreateUserForm } from './CreateUserForm';
import { RecoverAccountForm } from './RecoverAccountForm';

interface AuthCenterProps {
  onSuccess: (username: string, token: string) => void;
  readOnly?: boolean;
  sessionNotice?: string;
  initialTab?: 'signin' | 'create';
  onTabChange?: (nextTab: 'signin' | 'create') => void;
  onShowIntro?: () => void;
}

export function AuthCenter({
  onSuccess,
  readOnly = false,
  sessionNotice,
  initialTab = 'signin',
  onTabChange,
  onShowIntro,
}: AuthCenterProps) {
  const [tab, setTab] = useState<'signin' | 'create'>(initialTab);
  const [recovering, setRecovering] = useState(false);

  useEffect(() => {
    setTab(initialTab);
    setRecovering(false);
  }, [initialTab]);

  const activeTab = readOnly ? 'signin' : tab;
  const showBookmarkHint = shouldShowLoginBookmarkHint(readSkipIntroFlag());

  const selectTab = (next: 'signin' | 'create') => {
    setTab(next);
    setRecovering(false);
    onTabChange?.(next);
  };

  return (
    <div className="auth-center-container">
      <div className={`auth-card ${(activeTab === 'create' || recovering) ? 'recovery-card-wide' : ''}`}>
        <div className="auth-tabs">
          <button
            type="button"
            className={`auth-tab ${activeTab === 'signin' ? 'active' : ''}`}
            onClick={() => selectTab('signin')}
          >
            Sign In
          </button>
          {!readOnly && (
            <button
              type="button"
              className={`auth-tab ${activeTab === 'create' ? 'active' : ''}`}
              onClick={() => selectTab('create')}
            >
              Create Account
            </button>
          )}
        </div>
        <div className="auth-body">
          {sessionNotice && (
            <div className="alert-error mb-3" role="status">
              {sessionNotice}
            </div>
          )}
          {activeTab === 'signin' ? (
            recovering ? (
              <RecoverAccountForm
                onSuccess={onSuccess}
                onCancel={() => setRecovering(false)}
              />
            ) : (
              <SignInForm
                onSuccess={onSuccess}
                onForgotCredentials={readOnly ? undefined : () => setRecovering(true)}
              />
            )
          ) : (
            <CreateUserForm onSuccess={onSuccess} />
          )}
          {onShowIntro && (
            <div className="auth-intro-footer">
              <div>
                New to Planned Wallet?{' '}
                <button type="button" className="auth-intro-link" onClick={onShowIntro}>
                  Explore Product Overview
                </button>
              </div>
              {showBookmarkHint && (
                <div className="auth-bookmark-hint">
                  Bookmark <code>/?view=login</code> to open Sign In directly on any device.
                </div>
              )}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
