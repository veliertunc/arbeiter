"use client";
import { useId, useState } from "react";
import type { ButtonHTMLAttributes, InputHTMLAttributes, ReactNode } from "react";

export function Field({ label, hint, ...input }: { label: string; hint?: string } & InputHTMLAttributes<HTMLInputElement>) {
  const id = useId();
  return <div className="ui-field">
    <label htmlFor={id}>{label}</label>
    <input id={id} aria-describedby={hint ? `${id}-hint` : undefined} {...input} />
    {hint && <small id={`${id}-hint`}>{hint}</small>}
  </div>;
}

type ButtonProps = { variant?: "primary" | "secondary" | "danger"; busy?: boolean } & ButtonHTMLAttributes<HTMLButtonElement>;

export function Button({ variant = "primary", busy, disabled, children, type = "button", ...rest }: ButtonProps) {
  return <button type={type} className={`ui-button ${variant}`} disabled={disabled || busy} aria-busy={busy || undefined} {...rest}>{busy ? "Working…" : children}</button>;
}

/** Asks for a second click before running a destructive action. */
export function ConfirmButton({ label, confirmLabel, onConfirm }: { label: string; confirmLabel: string; onConfirm: () => Promise<void> }) {
  const [asking, setAsking] = useState(false);
  const [busy, setBusy] = useState(false);
  if (!asking) return <Button variant="secondary" onClick={() => setAsking(true)}>{label}</Button>;
  const confirm = async () => {
    setBusy(true);
    await onConfirm();
    setBusy(false);
    setAsking(false);
  };
  return <span className="ui-confirm">
    <Button variant="danger" busy={busy} onClick={() => void confirm()} autoFocus>{confirmLabel}</Button>
    <Button variant="secondary" disabled={busy} onClick={() => setAsking(false)}>Cancel</Button>
  </span>;
}

export type NoticeValue = { tone: "success" | "error"; text: string } | null;

export function Notice({ value }: { value: NoticeValue }) {
  return <div aria-live="polite">{value && <p className={`ui-notice ${value.tone}`}>{value.text}</p>}</div>;
}

export function Panel({ id, title, description, tone, children }: { id?: string; title: string; description?: string; tone?: "danger"; children: ReactNode }) {
  return <section id={id} className={`ui-panel ${tone ?? ""}`}>
    <header><h2>{title}</h2>{description && <p>{description}</p>}</header>
    {children}
  </section>;
}

export function PageTitle({ title, children }: { title: string; children: ReactNode }) {
  return <div className="ui-title"><h1>{title}</h1><p>{children}</p></div>;
}
