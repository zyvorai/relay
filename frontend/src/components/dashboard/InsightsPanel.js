// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

import React, { useEffect, useState } from 'react';
import { Text, View } from 'react-native';
import { FONT, S } from '../../theme';
import { useApp } from '../../state/AppContext';
import { Panel, PanelTitle } from '../Calm';
import { dailyMax, insightCards } from '../../utils/insights.mjs';

// How fast people respond and how often the outcome is proven, for the last 7 days.
export function InsightsPanel() {
  const { C, api, ready } = useApp();
  const [report, setReport] = useState(null);
  const [failed, setFailed] = useState(false);

  useEffect(() => {
    if (!ready) return undefined;
    let live = true;
    api
      .insights(7)
      .then((r) => live && setReport(r))
      .catch(() => live && setFailed(true));
    return () => {
      live = false;
    };
  }, [api, ready]);

  if (failed) {
    // Never vanish silently: say what happened. The rest of the dashboard works without it.
    return (
      <Panel accessibilityLabel="Insights, last 7 days">
        <PanelTitle>Last 7 days</PanelTitle>
        <Text style={{ color: C.muted, fontSize: 12 }}>Insights are unavailable right now. Reload the page to try again.</Text>
      </Panel>
    );
  }
  const cards = insightCards(report);
  const daily = report?.daily || [];
  const max = dailyMax(daily);

  return (
    <Panel accessibilityLabel="Insights, last 7 days">
      <PanelTitle>Last 7 days</PanelTitle>
      {report === null ? (
        <Text style={{ color: C.muted, fontSize: 12 }}>Loading…</Text>
      ) : (
        <>
          <View style={{ flexDirection: 'row', flexWrap: 'wrap', gap: S[4] }}>
            {cards.map((c) => (
              <View key={c.id} style={{ flex: 1, minWidth: 150 }} accessibilityLabel={`${c.label}: ${c.value}`}>
                <Text style={{ color: C.muted, fontSize: 15, fontWeight: '600', marginTop: S[3] }}>{c.label}</Text>
                <Text style={{ color: C.text, fontSize: 44, fontWeight: '600', letterSpacing: -1.2, fontFamily: FONT.display, marginTop: 6 }}>{c.value}</Text>
                <Text style={{ color: C.muted, fontSize: 13, lineHeight: 18, marginTop: 4 }}>{c.hint}</Text>
              </View>
            ))}
          </View>
          {daily.length > 0 ? (
            <View accessibilityLabel="Events per day" style={{ flexDirection: 'row', alignItems: 'flex-end', gap: 4, height: 44, marginTop: S[4] }}>
              {daily.map((d) => (
                <View
                  key={d.date}
                  accessibilityLabel={`${d.date}: ${d.events} events, ${d.verified} verified, ${d.failed} failed`}
                  style={{ flex: 1, height: Math.max(3, Math.round((d.events / max) * 44)), borderRadius: 3, backgroundColor: d.failed > 0 ? C.amber : C.accent, opacity: d.events ? 1 : 0.25 }}
                />
              ))}
            </View>
          ) : null}
          {report.truncated ? (
            <Text style={{ color: C.amber, fontSize: 11, marginTop: S[2] }}>Showing the newest 3000 events of this window.</Text>
          ) : null}
        </>
      )}
    </Panel>
  );
}
