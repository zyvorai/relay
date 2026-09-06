// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

// Generic apple.com/airpods-style "chapter" scaffold: a sticky local nav,
// a hero chapter, N story chapters, then a final full-height chapter that
// mounts the screen's real, functional console unmodified. Web-only — only
// ever imported from <Screen>.web.js files, so it never reaches native.

import React from 'react';
import { useApp } from '../state/AppContext';

export function scrollToChapter(id) {
  document.getElementById(id)?.scrollIntoView({ behavior: 'smooth', block: 'start' });
}

export function StoreChapterShell({
  localNav = [],
  heroKicker,
  heroTitle,
  heroTagline,
  heroCta,
  chapters = [],
  consoleId,
  children,
}) {
  // The console section mounts the real, functional app UI, which follows
  // the app's own light/dark theme (not the story chapters' fixed look) —
  // give it the app's actual background so text colors always have contrast.
  const { C } = useApp();

  return (
    <>
      <nav className="chapter-localnav" aria-label="Chapters">
        {localNav.map((item) => (
          <a
            key={item.id}
            href={`#${item.id}`}
            onClick={(e) => {
              e.preventDefault();
              scrollToChapter(item.id);
            }}
          >
            {item.label}
          </a>
        ))}
      </nav>
      <div className="chapter-page">
        <main className="chapter-scroll" aria-label="Overview">
          <section className="chapter chapter--hero" aria-label={heroKicker || 'Overview'}>
            <div className="chapter-inner">
              {heroKicker ? <p className="chapter-kicker">{heroKicker}</p> : null}
              <h1 className="chapter-title">{heroTitle}</h1>
              {heroTagline ? <p className="chapter-tagline">{heroTagline}</p> : null}
              {heroCta ? <div className="chapter-cta">{heroCta}</div> : null}
            </div>
          </section>

          {chapters.map((ch) => (
            <section
              key={ch.id}
              id={ch.id}
              className={`chapter${ch.tone === 'ink' ? ' chapter--ink' : ''}`}
              aria-label={ch.kicker || ch.title}
            >
              <div className="chapter-inner">
                {ch.kicker ? <p className="chapter-kicker">{ch.kicker}</p> : null}
                <h2 className="chapter-title">{ch.title}</h2>
                {ch.tagline ? <p className="chapter-tagline">{ch.tagline}</p> : null}
                {ch.visual ? <div className="chapter-visual">{ch.visual}</div> : null}
                {ch.spec ? (
                  <ul className="chapter-spec-grid">
                    {ch.spec.map((s) => (
                      <li key={s.label} className="chapter-spec">
                        <span className="chapter-spec-label">{s.label}</span>
                        <span className="chapter-spec-value">{s.value}</span>
                      </li>
                    ))}
                  </ul>
                ) : null}
                {ch.cta ? <div className="chapter-cta">{ch.cta}</div> : null}
              </div>
            </section>
          ))}

          <section
            id={consoleId}
            className="chapter chapter-console"
            aria-label="Console"
            style={{ backgroundColor: C.bg, minHeight: 0 }}
          >
            {children}
          </section>
        </main>
      </div>
    </>
  );
}
