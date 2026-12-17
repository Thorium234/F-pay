"use client";

import { useState, type FormEvent } from "react";
import Link from "next/link";

import { apiFetch, errorLines } from "@/lib/client";
import type { RegisterCompanyResult } from "@/types/api";

export default function RegisterForm() {
  const [companyName, setCompanyName] = useState("");
  const [registrationNumber, setRegistrationNumber] = useState("");
  const [county, setCounty] = useState("");
  const [contactPerson, setContactPerson] = useState("");
  const [companyEmail, setCompanyEmail] = useState("");
  const [companyPhone, setCompanyPhone] = useState("");
  const [fullName, setFullName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [confirmPassword, setConfirmPassword] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [errors, setErrors] = useState<string[]>([]);
  const [result, setResult] = useState<RegisterCompanyResult | null>(null);

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setErrors([]);
    const local: string[] = [];
    if (!companyName.trim()) local.push("Company name is required.");
    if (!fullName.trim()) local.push("Your full name is required.");
    if (!email.trim()) local.push("Email is required.");
    if (password.length < 8) local.push("Password must be at least 8 characters.");
    if (password !== confirmPassword) local.push("Passwords do not match.");
    if (local.length > 0) {
      setErrors(local);
      return;
    }
    setSubmitting(true);
    const res = await apiFetch<RegisterCompanyResult>("/api/auth/register-company", {
      method: "POST",
      body: {
        company_name: companyName.trim(),
        registration_number: registrationNumber.trim(),
        county: county.trim(),
        contact_person: contactPerson.trim(),
        company_email: companyEmail.trim(),
        company_phone: companyPhone.trim(),
        full_name: fullName.trim(),
        email: email.trim(),
        password,
      },
    });
    setSubmitting(false);
    if (!res.success || !res.data) {
      setErrors(errorLines(res.message ?? "Company registration failed.", res.error?.details));
      return;
    }
    setResult(res.data);
  }

  return (
    <div className="login-card register-card">
      <div className="login-brand">
        <span className="brand-mark" aria-hidden="true">
          F
        </span>
        <h1>F-Pay</h1>
      </div>

      {result ? (
        <>
          <p className="login-sub">
            Your company <strong>{result.company_name}</strong> is registered and waits for approval by the
            F-Pay platform administrator.
          </p>
          <div className="alert alert-success" role="status">
            <strong>Registration received</strong>
            <span>
              When the company is approved, sign in with {result.admin_email} on the normal sign in page.
            </span>
          </div>
          <p className="login-footnote">
            <Link href="/login" className="btn btn-primary">
              Go to sign in
            </Link>
          </p>
        </>
      ) : (
        <>
          <p className="login-sub">
            Register your agricultural company. A platform administrator checks the details and approves the
            company before you can sign in.
          </p>
          {errors.length > 0 ? (
            <div className="alert alert-error" role="alert">
              <strong>Company was not registered.</strong>
              <ul>
                {errors.map((line, index) => (
                  <li key={index}>{line}</li>
                ))}
              </ul>
            </div>
          ) : null}
          <form className="login-form" onSubmit={handleSubmit} noValidate>
            <div className="field">
              <label htmlFor="reg-company-name">Company name</label>
              <input
                id="reg-company-name"
                type="text"
                value={companyName}
                onChange={(event) => setCompanyName(event.target.value)}
                placeholder="Example Sugar Company"
                autoComplete="organization"
                required
              />
            </div>
            <div className="field">
              <label htmlFor="reg-company-number">Registration number</label>
              <input
                id="reg-company-number"
                type="text"
                value={registrationNumber}
                onChange={(event) => setRegistrationNumber(event.target.value)}
                placeholder="Optional"
                autoComplete="off"
              />
            </div>
            <div className="field">
              <label htmlFor="reg-county">County or region</label>
              <input
                id="reg-county"
                type="text"
                value={county}
                onChange={(event) => setCounty(event.target.value)}
                placeholder="Optional"
                autoComplete="off"
              />
            </div>
            <div className="field">
              <label htmlFor="reg-company-email">Official company email</label>
              <input
                id="reg-company-email"
                type="email"
                value={companyEmail}
                onChange={(event) => setCompanyEmail(event.target.value)}
                placeholder="Optional"
                autoComplete="off"
              />
            </div>
            <div className="field">
              <label htmlFor="reg-company-phone">Official company phone</label>
              <input
                id="reg-company-phone"
                type="text"
                inputMode="tel"
                value={companyPhone}
                onChange={(event) => setCompanyPhone(event.target.value)}
                placeholder="Optional"
                autoComplete="off"
              />
            </div>
            <div className="field">
              <label htmlFor="reg-contact-person">Contact person</label>
              <input
                id="reg-contact-person"
                type="text"
                value={contactPerson}
                onChange={(event) => setContactPerson(event.target.value)}
                placeholder="Optional"
                autoComplete="off"
              />
            </div>
            <div className="field">
              <label htmlFor="reg-full-name">Your full name</label>
              <input
                id="reg-full-name"
                type="text"
                value={fullName}
                onChange={(event) => setFullName(event.target.value)}
                placeholder="Company administrator"
                autoComplete="name"
                required
              />
            </div>
            <div className="field">
              <label htmlFor="reg-email">Your email (sign in email)</label>
              <input
                id="reg-email"
                type="email"
                value={email}
                onChange={(event) => setEmail(event.target.value)}
                placeholder="admin@company.co.ke"
                autoComplete="username"
                required
              />
            </div>
            <div className="field">
              <label htmlFor="reg-password">Password</label>
              <input
                id="reg-password"
                type="password"
                value={password}
                onChange={(event) => setPassword(event.target.value)}
                autoComplete="new-password"
                required
              />
              <span className="hint">At least 8 characters.</span>
            </div>
            <div className="field">
              <label htmlFor="reg-confirm-password">Confirm password</label>
              <input
                id="reg-confirm-password"
                type="password"
                value={confirmPassword}
                onChange={(event) => setConfirmPassword(event.target.value)}
                autoComplete="new-password"
                required
              />
            </div>
            <button type="submit" className="btn btn-primary" disabled={submitting}>
              {submitting ? "Registering…" : "Register company"}
            </button>
          </form>
          <p className="login-footnote">
            Already approved? <Link href="/login">Sign in</Link>
          </p>
        </>
      )}
    </div>
  );
}
