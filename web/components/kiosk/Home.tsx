"use client";

import { useEffect } from "react";
import { Icon } from "@/components/Icons";
import { useKiosk } from "./KioskContext";

/** Phase 1 home: three big buttons, the same every time (kiosk-steps.md 1.1). */
export function Home() {
  const k = useKiosk();
  const { t } = k;
  useEffect(() => {
    k.setScreenSpeech(`${t.homeTitle}. ${t.search}. ${t.talk}. ${t.task}. ${t.help}.`);
  }, [k, t]);

  const tiles = [
    { id: "search", icon: "i-book", title: t.search, sub: t.searchSub, tone: "c-blue", onClick: () => k.go({ name: "search" }) },
    { id: "talk", icon: "i-mic", title: t.talk, sub: t.talkSub, tone: "c-violet", onClick: () => k.go({ name: "talk" }) },
    { id: "task", icon: "i-idcard", title: t.task, sub: t.taskSub, tone: "c-green", onClick: () => { k.usage("start_task"); k.go({ name: "tasks" }); } },
  ];

  return (
    <div className="k-screen k-home">
      <h1 className="k-title">{t.homeTitle}</h1>
      <p className="k-sub">{t.homeSub}</p>
      <ul className="k-tiles" role="list">
        {tiles.map((tile) => (
          <li key={tile.id}>
            <button type="button" className={`k-tile ${tile.tone}`} onClick={tile.onClick} data-testid={`kiosk-home-${tile.id}`}>
              <span className="k-tile-icon" aria-hidden="true"><Icon id={tile.icon} /></span>
              <span className="k-tile-text">
                <b>{tile.title}</b>
                <small>{tile.sub}</small>
              </span>
              <span className="k-tile-go" aria-hidden="true"><Icon id="i-arrow" /></span>
            </button>
          </li>
        ))}
      </ul>
    </div>
  );
}
