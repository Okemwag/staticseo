"use client";

import Link from "next/link";
import { useState } from "react";
import { useSearchParams } from "next/navigation";
import { auth } from "@/lib/auth";
import { APIError } from "@/lib/api";

export default function ResetPasswordClient() {
  const searchParams = useSearchParams();
  const token = searchParams?.get("token");

  const [email, setEmail] = useState("");
  const [newPassword, setNewPassword] = useState("");
  const [confirmPassword, setConfirmPassword] = useState("");
  const [error, setError] = useState("");
  const [success, setSuccess] = useState("");
  const [loading, setLoading] = useState(false);

  const handleRequestReset = async (e: React.FormEvent) => {
    e.preventDefault();
    setError("");
    setSuccess("");
    setLoading(true);

    try {
      await auth.requestPasswordReset(email);
      setSuccess("Password reset link sent! Check your email.");
      setEmail("");
    } catch (err) {
      if (err instanceof APIError) {
        setError(err.message);
      } else {
        setError("Failed to send reset link. Please try again.");
      }
    } finally {
      setLoading(false);
    }
  };

  const handleResetPassword = async (e: React.FormEvent) => {
    e.preventDefault();
    setError("");
    setSuccess("");

    if (newPassword !== confirmPassword) {
      setError("Passwords don't match");
      return;
    }

    if (newPassword.length < 8) {
      setError("Password must be at least 8 characters");
      return;
    }

    if (!token) {
      setError("Reset token is missing");
      return;
    }

    setLoading(true);

    try {
      await auth.resetPassword(token, newPassword);
      setSuccess("Password reset successfully! You can now log in.");
    } catch (err) {
      if (err instanceof APIError) {
        setError(err.message);
      } else {
        setError("Failed to reset password. Please try again.");
      }
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="min-h-screen bg-[#0B1220] micro-grid flex items-center justify-center px-6 py-12">
      <div className="w-full max-w-md">
        <Link href="/" className="inline-block mb-8">
          <div className="flex items-center gap-2">
            <div className="w-10 h-10 rounded-lg bg-linear-to-br from-[#2DE2E6] to-[#2DE2E6]/60 flex items-center justify-center">
              <svg className="w-6 h-6 text-[#0B1220]" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5">
                <path d="M3 12h4l3-9 4 18 3-9h4" />
              </svg>
            </div>
            <span className="text-xl font-bold text-[#EAF0FF] font-heading">RankPulse</span>
          </div>
        </Link>

        <div className="pl-card p-8">
          <div className="mb-8">
            <h1 className="text-3xl font-bold text-[#EAF0FF] mb-2 font-heading">
              {token ? "Reset password" : "Forgot password?"}
            </h1>
            <p className="text-[#9FB0D0]">
              {token
                ? "Enter your new password below"
                : "Enter your email and we'll send you a reset link"}
            </p>
          </div>

          {error && (
            <div className="bg-[#FF4D6D]/10 border border-[#FF4D6D]/30 text-[#FF4D6D] px-4 py-3 rounded-[10px] mb-6 text-sm">
              {error}
            </div>
          )}

          {success && (
            <div className="bg-[#22C55E]/10 border border-[#22C55E]/30 text-[#22C55E] px-4 py-3 rounded-[10px] mb-6 text-sm">
              {success}
            </div>
          )}

          {!token ? (
            <form onSubmit={handleRequestReset} className="space-y-5">
              <div>
                <label htmlFor="email" className="block text-sm font-semibold text-[#EAF0FF] mb-2">
                  Email
                </label>
                <input
                  id="email"
                  type="email"
                  value={email}
                  onChange={(e) => setEmail(e.target.value)}
                  required
                  autoComplete="email"
                  className="w-full px-4 py-3 bg-[#0F1A2E] border border-[rgba(45,226,230,0.2)] rounded-[10px] text-sm text-[#EAF0FF] placeholder-[#9FB0D0]/50 focus:outline-none focus:border-[#2DE2E6] transition-all"
                  placeholder="you@company.com"
                />
              </div>

              <button
                type="submit"
                disabled={loading}
                className="w-full bg-[#2DE2E6] text-[#0B1220] py-3.5 rounded-[14px] font-semibold hover:bg-[#2DE2E6]/90 disabled:opacity-50 disabled:cursor-not-allowed transition-all"
              >
                {loading ? "Sending..." : "Send reset link"}
              </button>

              <div className="text-center">
                <Link href="/login" className="text-sm text-[#2DE2E6] hover:text-[#2DE2E6]/80 font-medium">
                  Back to login
                </Link>
              </div>
            </form>
          ) : (
            <form onSubmit={handleResetPassword} className="space-y-5">
              <div>
                <label htmlFor="newPassword" className="block text-sm font-semibold text-[#EAF0FF] mb-2">
                  New password
                </label>
                <input
                  id="newPassword"
                  type="password"
                  value={newPassword}
                  onChange={(e) => setNewPassword(e.target.value)}
                  required
                  minLength={8}
                  autoComplete="new-password"
                  className="w-full px-4 py-3 bg-[#0F1A2E] border border-[rgba(45,226,230,0.2)] rounded-[10px] text-sm text-[#EAF0FF] placeholder-[#9FB0D0]/50 focus:outline-none focus:border-[#2DE2E6] transition-all"
                  placeholder="••••••••"
                />
                <p className="text-xs text-[#9FB0D0] mt-2">At least 8 characters</p>
              </div>

              <div>
                <label htmlFor="confirmPassword" className="block text-sm font-semibold text-[#EAF0FF] mb-2">
                  Confirm password
                </label>
                <input
                  id="confirmPassword"
                  type="password"
                  value={confirmPassword}
                  onChange={(e) => setConfirmPassword(e.target.value)}
                  required
                  minLength={8}
                  autoComplete="new-password"
                  className="w-full px-4 py-3 bg-[#0F1A2E] border border-[rgba(45,226,230,0.2)] rounded-[10px] text-sm text-[#EAF0FF] placeholder-[#9FB0D0]/50 focus:outline-none focus:border-[#2DE2E6] transition-all"
                  placeholder="••••••••"
                />
              </div>

              <button
                type="submit"
                disabled={loading}
                className="w-full bg-[#2DE2E6] text-[#0B1220] py-3.5 rounded-[14px] font-semibold hover:bg-[#2DE2E6]/90 disabled:opacity-50 disabled:cursor-not-allowed transition-all"
              >
                {loading ? "Resetting..." : "Reset password"}
              </button>

              {success && (
                <div className="text-center">
                  <Link href="/login" className="text-sm text-[#2DE2E6] hover:text-[#2DE2E6]/80 font-medium">
                    Go to login
                  </Link>
                </div>
              )}
            </form>
          )}
        </div>
      </div>
    </div>
  );
}
