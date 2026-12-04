'use client';

import { useEffect, useState } from 'react';
import { STAGE_BANNER_TEXT, isStagingBrowser } from '../lib/environment';
import { MAINTENANCE_BANNER_TEXT } from '../lib/maintenance';

interface BannerProps {
  username?: string;
  isSubscriber?: boolean;
  onUserClick?: () => void;
  onSignOut?: () => void;
  onLogoClick?: () => void;
  readOnly?: boolean;
}

export function Banner({
  username,
  isSubscriber,
  onUserClick,
  onSignOut,
  onLogoClick,
  readOnly = false,
}: BannerProps) {
  const [isStaging, setIsStaging] = useState(false);

  useEffect(() => {
    setIsStaging(isStagingBrowser());
  }, []);

  return (
    <>
      {isStaging && (
        <div className="staging-banner" role="alert">
          {STAGE_BANNER_TEXT}
        </div>
      )}
      {readOnly && (
        <div className="maintenance-banner" role="alert">
          {MAINTENANCE_BANNER_TEXT}
        </div>
      )}
      <header className="banner">
        {onLogoClick ? (
          <button
            type="button"
            className="banner-logo banner-logo-btn"
            onClick={onLogoClick}
            title="View Planned Wallet overview"
          >
            <img
              src="/planned-wallet-icon.svg"
              alt="Planned Wallet"
              className="banner-icon"
              width={36}
              height={36}
            />
            <div className="banner-brand">
              <span className="banner-title">Planned Wallet</span>
              <span className="banner-tagline">Every Account. Zero Bank Logins.</span>
            </div>
          </button>
        ) : (
          <div className="banner-logo">
            <img
              src="/planned-wallet-icon.svg"
              alt="Planned Wallet"
              className="banner-icon"
              width={36}
              height={36}
            />
            <div className="banner-brand">
              <span className="banner-title">Planned Wallet</span>
              <span className="banner-tagline">Every Account. Zero Bank Logins.</span>
            </div>
          </div>
        )}
        {username && onSignOut && (
          <div className="banner-user">
            <div className="banner-user-identity">
              <span className="banner-username">
                Signed in as:{' '}
                {onUserClick ? (
                  <button
                    type="button"
                    className="banner-user-button"
                    onClick={onUserClick}
                    title="View user details"
                    aria-label={`View user details for ${username}`}
                  >
                    <strong>{username}</strong>
                  </button>
                ) : (
                  <strong>{username}</strong>
                )}
              </span>
              {typeof isSubscriber === 'boolean' && (
                <span
                  className={`tier-pill ${isSubscriber ? 'tier-pill-premium' : 'tier-pill-basic'}`}
                  data-testid="session-tier-pill"
                >
                  {isSubscriber ? 'Premium' : 'Basic'}
                </span>
              )}
            </div>
            <button type="button" className="btn-secondary btn-sm" onClick={onSignOut}>
              Sign Out
            </button>
          </div>
        )}
      </header>
    </>
  );
}
