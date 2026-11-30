"use client";

import { useRouter } from "next/navigation";
import { useEffect, useMemo, useRef, useState } from "react";
import { Icon } from "@/components/Icons";
import {
  api, ApiError, errorMessage, JOURNEY_STEPS,
  type FormField, type FormTemplate, type HandbookItem, type Journey, type JourneyStep, type User,
} from "@/lib/api";
import { appUrl, LOGIN_PATH, maskIdCard, savePendingTask, TEMPLATE_DOCS } from "@/lib/kiosk";
import { useSession } from "@/lib/useSession";
import { useKiosk } from "./KioskContext";

type Service = { title: string; handbookId: string };

/** Phase 2 entry: verify first, then list saved requests or start one (kiosk-steps.md 2.1-2.2). */
export function Tasks({ service }: { service?: Service }) {
  const { ready, user } = useSession();
  if (!ready) return null;
  if (!user) return <LoginGate service={service} />;
  return <TaskHome user={user} service={service} />;
}

function LoginGate({ service }: { service?: Service }) {
  const k = useKiosk();
  const { t } = k;
  const router = useRouter();
  useEffect(() => {
    k.setScreenSpeech(`${t.loginTitle}. ${t.loginBody}`);
  }, [k, t]);
  return (
    <div className="k-screen">
      <h1 className="k-title">{t.loginTitle}</h1>
      <p className="k-sub">{t.loginBody}</p>
      {service && <p className="k-note">{t.forService}: <b>{service.title}</b></p>}
      <ul className="k-tiles" role="list">
        <li>
          <button type="button" className="k-tile c-violet" disabled aria-describedby="k-card-soon">
            <span className="k-tile-icon" aria-hidden="true"><Icon id="i-idcard" /></span>
            <span className="k-tile-text"><b>{t.loginCard}</b><small id="k-card-soon">{t.loginCardSoon}</small></span>
          </button>
        </li>
        <li>
          <button
            type="button"
            className="k-tile c-blue"
            onClick={() => {
              savePendingTask({ service });
              router.push(LOGIN_PATH);
            }}
            data-testid="kiosk-login-phone"
          >
            <span className="k-tile-icon" aria-hidden="true"><Icon id="i-phone" /></span>
            <span className="k-tile-text"><b>{t.loginPhone}</b><small>{t.demo}</small></span>
            <span className="k-tile-go" aria-hidden="true"><Icon id="i-arrow" /></span>
          </button>
        </li>
      </ul>
    </div>
  );
}

type Mode = { kind: "list" } | { kind: "choose" } | { kind: "journey"; id: number };

function TaskHome({ user, service }: { user: User; service?: Service }) {
  const k = useKiosk();
  const { t, lang } = k;
  const [mode, setMode] = useState<Mode>(service ? { kind: "choose" } : { kind: "list" });
  const [journeys, setJourneys] = useState<Journey[] | null>(null);
  const [templates, setTemplates] = useState<FormTemplate[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  const [reload, setReload] = useState(0);
  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        const [list, forms] = await Promise.all([api.listJourneys(), api.listForms()]);
        if (cancelled) return;
        setJourneys(list);
        setTemplates(forms);
      } catch (err) {
        if (!cancelled) setError(errorMessage(err));
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [reload]);

  const open = (journeys ?? []).filter((j) => j.status === "active" || j.status === "paused");
  const done = (journeys ?? []).filter((j) => j.status === "submitted");

  useEffect(() => {
    if (mode.kind === "list") {
      k.setScreenSpeech(`${t.tasksTitle}. ${open.length ? open.map((j) => j.service).join(", ") : t.tasksNone}`);
    }
  }, [mode.kind, open, k, t]);

  const start = async (code: string) => {
    const tpl = templates.find((f) => f.code === code);
    if (!tpl) return;
    setBusy(true);
    setError(null);
    try {
      const title = service?.title || (code === "power_of_attorney" ? t.poa : t.petition);
      const j = await api.createJourney(k.meta(), Number(tpl.id), title, service?.handbookId ?? "");
      setMode({ kind: "journey", id: j.id });
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusy(false);
    }
  };

  const resume = async (j: Journey) => {
    setError(null);
    try {
      if (j.status === "paused") await api.updateJourney(j.id, k.meta(), { status: "active" });
      setMode({ kind: "journey", id: j.id });
    } catch (err) {
      setError(errorMessage(err));
    }
  };

  if (mode.kind === "journey") {
    return <JourneyView id={mode.id} user={user} onExit={() => { setMode({ kind: "list" }); setReload((n) => n + 1); }} />;
  }

  const fmt = (iso: string) => new Date(iso).toLocaleString(lang === "th" ? "th-TH" : "en-GB", { dateStyle: "medium", timeStyle: "short" });

  if (mode.kind === "choose") {
    const options = [
      { code: "general_petition", title: t.petition, sub: t.petitionSub, icon: "i-receipt", tone: "c-blue" },
      { code: "power_of_attorney", title: t.poa, sub: t.poaSub, icon: "i-hand", tone: "c-green" },
    ];
    return (
      <div className="k-screen">
        <h1 className="k-title">{t.chooseTitle}</h1>
        {service && <p className="k-sub">{t.forService}: <b>{service.title}</b></p>}
        {error && <p className="k-error" role="alert">{error}</p>}
        <ul className="k-tiles" role="list">
          {options.map((o) => (
            <li key={o.code}>
              <button type="button" className={`k-tile ${o.tone}`} disabled={busy || !templates.length} onClick={() => void start(o.code)} data-testid={`kiosk-start-${o.code}`}>
                <span className="k-tile-icon" aria-hidden="true"><Icon id={o.icon} /></span>
                <span className="k-tile-text"><b>{o.title}</b><small>{o.sub}</small></span>
                <span className="k-tile-go" aria-hidden="true"><Icon id="i-arrow" /></span>
              </button>
            </li>
          ))}
        </ul>
        {open.length > 0 && (
          <div className="k-acts"><button type="button" className="k-btn" onClick={() => setMode({ kind: "list" })}>{t.tasksOpen} ({open.length})</button></div>
        )}
      </div>
    );
  }

  return (
    <div className="k-screen">
      <h1 className="k-title">{t.tasksTitle}</h1>
      <p className="k-sub">{t.signedInAs}: {user.name || user.phone.replace(/^(\d{3})\d{3}/, "$1•••")}</p>
      {error && <p className="k-error" role="alert">{error}</p>}
      <div className="k-acts">
        <button type="button" className="k-btn primary" onClick={() => setMode({ kind: "choose" })} data-testid="kiosk-task-new">
          <Icon id="i-plus" />{t.tasksNew}
        </button>
      </div>
      <h2 className="k-h2">{t.tasksOpen}</h2>
      {journeys === null ? (
        <p className="k-note">{t.searching}</p>
      ) : open.length === 0 ? (
        <p className="k-note">{t.tasksNone}</p>
      ) : (
        <ul className="k-journeys" role="list">
          {open.map((j) => (
            <li key={j.id} className="k-journey-row">
              <div>
                <b>{j.service}</b>
                <small>{j.template_title} · {t.ref} {j.ref_code}</small>
                <small>{t.stepOf(JOURNEY_STEPS.indexOf(j.step) + 1, JOURNEY_STEPS.length)}: {t.stepNames[JOURNEY_STEPS.indexOf(j.step)]} · {t.statusNames[j.status]} · {t.savedAt} {fmt(j.updated_at)}</small>
              </div>
              <button type="button" className="k-btn primary" onClick={() => void resume(j)} data-testid="kiosk-task-resume">{t.resume}</button>
            </li>
          ))}
        </ul>
      )}
      {done.length > 0 && (
        <>
          <h2 className="k-h2">{t.statusNames.submitted}</h2>
          <ul className="k-journeys" role="list">
            {done.slice(0, 5).map((j) => (
              <li key={j.id} className="k-journey-row done">
                <div>
                  <b>{j.service}</b>
                  <small>{t.requestNo} {j.request_no} · {fmt(j.updated_at)}</small>
                </div>
              </li>
            ))}
          </ul>
        </>
      )}
    </div>
  );
}

/* ---------- one journey, step by step ---------- */

const PROFILE_KEYS: Record<string, "name" | "phone"> = { grantor_name: "name", applicant_name: "name", phone: "phone" };

function JourneyView({ id, user, onExit }: { id: number; user: User; onExit: () => void }) {
  const k = useKiosk();
  const { t, lang } = k;
  const [j, setJ] = useState<Journey | null>(null);
  const [tpl, setTpl] = useState<FormTemplate | null>(null);
  const [hb, setHb] = useState<HandbookItem | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [paused, setPaused] = useState(false);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        const journey = await api.getJourney(id);
        const form = await api.getForm(journey.template_id);
        if (cancelled) return;
        setJ(journey);
        setTpl(form);
        if (journey.handbook_id) api.getHandbook(journey.handbook_id).then((h) => !cancelled && setHb(h)).catch(() => {});
      } catch (err) {
        if (!cancelled) setError(errorMessage(err));
      }
    })();
    return () => {
      cancelled = true;
      k.setJourneyId(null);
    };
  }, [id, k]);
  useEffect(() => {
    if (j) k.setJourneyId(id, (j.status === "active" || j.status === "paused") && !paused);
  }, [id, j, paused, k]);

  const act = async (fn: () => Promise<Journey>) => {
    setBusy(true);
    setError(null);
    try {
      const next = await fn();
      setJ(next);
      return next;
    } catch (err) {
      setError(errorMessage(err));
      return null;
    } finally {
      setBusy(false);
    }
  };
  const goStep = (step: JourneyStep) => act(() => api.updateJourney(id, k.meta(), { step }));

  const pause = async () => {
    const next = await act(() => api.updateJourney(id, k.meta(), { status: "paused" }));
    if (next) setPaused(true);
  };

  const slipFor = (journey: Journey) => ({
    title: journey.service,
    ref: journey.ref_code,
    lines: [
      [t.chooseTitle, journey.template_title],
      [t.stepOf(JOURNEY_STEPS.indexOf(journey.step) + 1, JOURNEY_STEPS.length), t.stepNames[JOURNEY_STEPS.indexOf(journey.step)]],
      ...(journey.request_no ? [[t.requestNo, journey.request_no] as [string, string]] : []),
    ] as [string, string][],
    next: [
      ...(journey.status === "submitted" ? [t.doneBody] : [t.pausedBody]),
      ...(TEMPLATE_DOCS[tpl?.code ?? ""] ?? []).map((d) => d[lang]),
    ],
    qr: appUrl(journey.request_id ? `/requests/${journey.request_id}` : "/requests"),
  });

  const printSlip = (journey: Journey) => {
    k.print(slipFor(journey));
    api.journeyEvent(id, k.meta(), "printed").catch(() => {});
    k.usage("print", "journey");
  };

  if (error && !j) return <div className="k-screen"><p className="k-error" role="alert">{error}</p></div>;
  if (!j || !tpl) return <div className="k-screen"><p className="k-note">{t.searching}</p></div>;

  if (paused) {
    return (
      <div className="k-screen">
        <h1 className="k-title">{t.pausedTitle}</h1>
        <p className="k-sub">{t.pausedBody}</p>
        <p className="k-ref">{t.ref}: <b>{j.ref_code}</b></p>
        <div className="k-acts">
          <button type="button" className="k-btn" onClick={() => printSlip(j)}><Icon id="i-receipt" />{t.print}</button>
          <button type="button" className="k-btn primary" onClick={k.endSession} data-testid="kiosk-journey-finish">{t.finish}</button>
        </div>
      </div>
    );
  }

  const stepIdx = JOURNEY_STEPS.indexOf(j.step);
  const closed = j.status === "abandoned" || j.status === "expired";

  return (
    <div className="k-screen k-journey">
      <p className="k-eyebrow">{j.template_title} · {t.ref} {j.ref_code}</p>
      <h1 className="k-title">{j.service}</h1>
      <ol className="k-progress" aria-label={t.stepOf(stepIdx + 1, JOURNEY_STEPS.length)}>
        {JOURNEY_STEPS.map((s, i) => (
          <li key={s} className={i < stepIdx ? "done" : i === stepIdx ? "now" : ""} aria-current={i === stepIdx ? "step" : undefined}>
            <span aria-hidden="true">{i < stepIdx ? <Icon id="i-ok" /> : i + 1}</span>
            {t.stepNames[i]}
          </li>
        ))}
      </ol>
      <p className="k-note" aria-live="polite">{t.stepOf(stepIdx + 1, JOURNEY_STEPS.length)}</p>
      {error && <p className="k-error" role="alert">{error}</p>}
      {closed && <p className="k-error" role="alert">{t.statusNames[j.status]}</p>}

      {!closed && j.step === "consent" && (
        <ConsentStep busy={busy} onYes={() => act(() => api.consentJourney(id, k.meta(), k.meta().input_mode === "voice" ? "voice" : "touch"))} onNo={onExit} />
      )}
      {!closed && j.step === "documents" && (
        <DocumentsStep code={tpl.code} handbook={hb} busy={busy} onNext={() => goStep("form")} />
      )}
      {!closed && j.step === "form" && (
        <FormStep journey={j} template={tpl} user={user} onSaved={setJ} onNext={() => goStep("review")} />
      )}
      {!closed && j.step === "review" && (
        <ReviewStep
          journey={j}
          template={tpl}
          user={user}
          busy={busy}
          onEdit={() => goStep("form")}
          onSubmit={() => act(() => api.submitJourney(id, k.meta()))}
        />
      )}
      {j.step === "done" && (
        <section className="k-panel k-done" aria-labelledby="k-done-title">
          <span className="k-dialog-icon ok" aria-hidden="true"><Icon id="i-ok" /></span>
          <h2 id="k-done-title" className="k-h2">{t.doneTitle}</h2>
          <p>{t.doneBody}</p>
          <p className="k-ref">{t.requestNo}: <b data-testid="kiosk-request-no">{j.request_no}</b></p>
          <div className="k-acts">
            <button type="button" className="k-btn" onClick={() => printSlip(j)} data-testid="kiosk-journey-print"><Icon id="i-receipt" />{t.print}</button>
            <button type="button" className="k-btn primary" onClick={k.endSession} data-testid="kiosk-journey-finish">{t.finish}</button>
          </div>
        </section>
      )}

      {!closed && j.step !== "done" && (
        <div className="k-journey-foot">
          {j.step !== "consent" && (
            <button type="button" className="k-btn" disabled={busy} onClick={() => void pause()} data-testid="kiosk-journey-pause">{t.pause}</button>
          )}
          <DiscardButton onDiscard={async () => { if (await act(() => api.discardJourney(id, k.meta()))) onExit(); }} />
        </div>
      )}
    </div>
  );
}

function DiscardButton({ onDiscard }: { onDiscard: () => void }) {
  const { t } = useKiosk();
  const [ask, setAsk] = useState(false);
  return ask ? (
    <span className="k-confirm">
      <button type="button" className="k-btn danger" onClick={onDiscard} data-testid="kiosk-journey-discard-confirm">{t.discardConfirm}</button>
      <button type="button" className="k-btn" onClick={() => setAsk(false)}>{t.back}</button>
    </span>
  ) : (
    <button type="button" className="k-link" onClick={() => setAsk(true)}>{t.discard}</button>
  );
}

function ConsentStep({ busy, onYes, onNo }: { busy: boolean; onYes: () => void; onNo: () => void }) {
  const k = useKiosk();
  const { t } = k;
  useEffect(() => {
    k.setScreenSpeech(`${t.consentTitle}. ${t.consentBody.join(" ")}`);
  }, [k, t]);
  return (
    <section className="k-panel" aria-labelledby="k-consent-title">
      <h2 id="k-consent-title" className="k-h2">{t.consentTitle}</h2>
      <ul className="k-bullets">{t.consentBody.map((line) => <li key={line}>{line}</li>)}</ul>
      <div className="k-acts">
        <button type="button" className="k-btn primary" disabled={busy} onClick={onYes} data-testid="kiosk-consent-yes">{t.consentYes}</button>
        <button type="button" className="k-btn" onClick={onNo}>{t.consentNo}</button>
      </div>
    </section>
  );
}

function DocumentsStep({ code, handbook, busy, onNext }: { code: string; handbook: HandbookItem | null; busy: boolean; onNext: () => void }) {
  const k = useKiosk();
  const { t, lang } = k;
  const docs = useMemo(() => (TEMPLATE_DOCS[code] ?? []).map((d) => d[lang]), [code, lang]);
  const [have, setHave] = useState<Record<string, boolean>>({});
  useEffect(() => {
    k.setScreenSpeech(`${t.docsTitle}. ${docs.join(". ")}`);
  }, [docs, k, t]);
  return (
    <section className="k-panel" aria-labelledby="k-docs-title">
      <h2 id="k-docs-title" className="k-h2">{t.docsTitle}</h2>
      <p className="k-note">{t.docsSub}</p>
      {handbook && handbook.doc_count > 0 && <p className="k-note">{t.docsFromHandbook(handbook.doc_count)}</p>}
      <ul className="k-checks" role="list">
        {docs.map((d) => (
          <li key={d}>
            <button type="button" className="k-check" role="checkbox" aria-checked={!!have[d]} onClick={() => setHave({ ...have, [d]: !have[d] })}>
              <span className="k-box" aria-hidden="true">{have[d] && <Icon id="i-ok" />}</span>
              {d}
            </button>
          </li>
        ))}
      </ul>
      <div className="k-acts">
        <button type="button" className="k-btn primary" disabled={busy} onClick={onNext} data-testid="kiosk-docs-next">{t.next}<Icon id="i-arrow" /></button>
      </div>
    </section>
  );
}

function initialValues(template: FormTemplate, data: Record<string, string>, user: User): Record<string, string> {
  const out: Record<string, string> = {};
  for (const f of template.fields) {
    let v = data[f.key] ?? "";
    if (!v && PROFILE_KEYS[f.key] === "name") v = user.name;
    if (!v && PROFILE_KEYS[f.key] === "phone") v = user.phone;
    if (!v && f.type === "date") v = new Date().toISOString().slice(0, 10);
    out[f.key] = v;
  }
  return out;
}

function FormStep({ journey, template, user, onSaved, onNext }: {
  journey: Journey; template: FormTemplate; user: User; onSaved: (j: Journey) => void; onNext: () => void;
}) {
  const k = useKiosk();
  const { t } = k;
  const [values, setValues] = useState(() => initialValues(template, journey.data ?? {}, user));
  const savedRef = useRef<Record<string, string>>({ ...(journey.data ?? {}) });
  const [fieldErr, setFieldErr] = useState<Record<string, string>>({});
  const [state, setState] = useState<"idle" | "saving" | "saved">("idle");

  useEffect(() => {
    k.setScreenSpeech(`${t.formTitle}. ${template.fields.map((f) => f.label).join(", ")}`);
  }, [k, t, template]);

  /** Saves the fields that differ from the server copy; returns false when a value is rejected. */
  const save = async (keys: string[]): Promise<boolean> => {
    const changed: Record<string, string> = {};
    for (const key of keys) if ((values[key] ?? "") !== (savedRef.current[key] ?? "")) changed[key] = values[key] ?? "";
    if (!Object.keys(changed).length) return true;
    setState("saving");
    try {
      const next = await api.updateJourney(journey.id, k.meta(), { data: changed });
      savedRef.current = { ...savedRef.current, ...changed };
      setFieldErr((e) => {
        const copy = { ...e };
        for (const key of Object.keys(changed)) delete copy[key];
        return copy;
      });
      onSaved(next);
      setState("saved");
      return true;
    } catch (err) {
      setState("idle");
      if (err instanceof ApiError && err.field) setFieldErr((e) => ({ ...e, [err.field as string]: err.message }));
      else setFieldErr((e) => ({ ...e, _: errorMessage(err) }));
      return false;
    }
  };

  const next = async () => {
    if (await save(template.fields.map((f) => f.key))) onNext();
  };

  return (
    <section className="k-panel" aria-labelledby="k-form-title">
      <h2 id="k-form-title" className="k-h2">{t.formTitle}</h2>
      <p className="k-note">{t.formSub}</p>
      <form className="k-form" onSubmit={(e) => { e.preventDefault(); void next(); }} noValidate>
        {template.fields.map((f) => (
          <FieldInput
            key={f.key}
            field={f}
            value={values[f.key] ?? ""}
            error={fieldErr[f.key]}
            onChange={(v) => setValues({ ...values, [f.key]: v })}
            onBlur={() => void save([f.key])}
          />
        ))}
        {fieldErr._ && <p className="k-error" role="alert">{fieldErr._}</p>}
        <p className="k-save-state" role="status">{state === "saving" ? t.saving : state === "saved" ? t.saved : ""}</p>
        <div className="k-acts">
          <button type="submit" className="k-btn primary" data-testid="kiosk-form-next">{t.next}<Icon id="i-arrow" /></button>
        </div>
      </form>
    </section>
  );
}

function FieldInput({ field, value, error, onChange, onBlur }: {
  field: FormField; value: string; error?: string; onChange: (v: string) => void; onBlur: () => void;
}) {
  const { t } = useKiosk();
  const id = `k-f-${field.key}`;
  const common = {
    id,
    value,
    onBlur,
    "aria-invalid": error ? true : undefined,
    "aria-describedby": error ? `${id}-err` : undefined,
    required: field.required,
    "data-testid": `kiosk-field-${field.key}`,
  };
  return (
    <div className={`k-field${error ? " bad" : ""}`}>
      <label htmlFor={id}>
        {field.label}
        {field.required && <span className="k-req"> ({t.required})</span>}
      </label>
      {field.type === "textarea" ? (
        <textarea {...common} rows={3} onChange={(e) => onChange(e.target.value)} />
      ) : (
        <input
          {...common}
          type={field.type === "date" ? "date" : field.type === "phone" ? "tel" : "text"}
          inputMode={field.type === "id_card" || field.type === "phone" ? "numeric" : undefined}
          maxLength={field.type === "id_card" ? 17 : field.type === "phone" ? 12 : undefined}
          autoComplete="off"
          onChange={(e) => onChange(e.target.value)}
        />
      )}
      {error && <small id={`${id}-err`} className="k-field-err">{error}</small>}
    </div>
  );
}

function ReviewStep({ journey, template, user, busy, onEdit, onSubmit }: {
  journey: Journey; template: FormTemplate; user: User; busy: boolean; onEdit: () => void; onSubmit: () => void;
}) {
  const k = useKiosk();
  const { t } = k;
  const values = initialValues(template, journey.data ?? {}, user);
  const shown = (f: FormField) => (f.type === "id_card" ? maskIdCard(values[f.key]) : values[f.key]);
  const missing = template.fields.filter((f) => f.required && !values[f.key]);

  useEffect(() => {
    k.setScreenSpeech(`${t.reviewTitle}. ${template.fields.map((f) => `${f.label}: ${shown(f) || t.missing}`).join(". ")}`);
    // values come from the journey; speech follows it
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [journey, template, k, t]);

  return (
    <section className="k-panel" aria-labelledby="k-review-title">
      <h2 id="k-review-title" className="k-h2">{t.reviewTitle}</h2>
      <p className="k-note">{t.reviewSub}</p>
      <dl className="k-review">
        {template.fields.map((f) => (
          <div key={f.key} className={!values[f.key] && f.required ? "missing" : ""}>
            <dt>{f.label}</dt>
            <dd>{shown(f) || <em>{t.missing}</em>}</dd>
          </div>
        ))}
      </dl>
      <div className="k-acts">
        <button type="button" className="k-btn primary" disabled={busy || missing.length > 0} onClick={onSubmit} data-testid="kiosk-review-submit">
          {busy ? t.submitting : t.submit}
        </button>
        <button type="button" className="k-btn" onClick={onEdit} data-testid="kiosk-review-edit">{t.edit}</button>
      </div>
    </section>
  );
}
