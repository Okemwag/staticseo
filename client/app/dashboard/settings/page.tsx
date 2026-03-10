"use client";

import { useState, useEffect } from "react";
import { useAuth } from "@/lib/auth-context";
import { Button } from "@/components/ui/button";
import { Settings, User, Key, AlertTriangle } from "lucide-react";

export default function SettingsPage() {
    const { user } = useAuth();
    const [profile, setProfile] = useState({ name: "", email: "" });
    const [password, setPassword] = useState({ current: "", new: "", confirm: "" });
    const [saving, setSaving] = useState(false);
    const [message, setMessage] = useState({ type: "", text: "" });

    useEffect(() => {
        if (user) {
            setProfile({
                name: user.email.split("@")[0],
                email: user.email,
            });
        }
    }, [user]);

    const handleProfileSubmit = async (e: React.FormEvent) => {
        e.preventDefault();
        setSaving(true);
        setMessage({ type: "", text: "" });
        // TODO: Implement profile update API
        setTimeout(() => {
            setMessage({ type: "success", text: "Profile updated successfully" });
            setSaving(false);
        }, 500);
    };

    const handlePasswordSubmit = async (e: React.FormEvent) => {
        e.preventDefault();
        if (password.new !== password.confirm) {
            setMessage({ type: "error", text: "Passwords do not match" });
            return;
        }
        if (password.new.length < 8) {
            setMessage({ type: "error", text: "Password must be at least 8 characters" });
            return;
        }
        setSaving(true);
        setMessage({ type: "", text: "" });
        // TODO: Implement password change API
        setTimeout(() => {
            setMessage({ type: "success", text: "Password updated successfully" });
            setPassword({ current: "", new: "", confirm: "" });
            setSaving(false);
        }, 500);
    };

    return (
        <div className="max-w-2xl mx-auto space-y-8">
            {/* Header */}
            <div className="flex items-center gap-4">
                <div className="w-12 h-12 rounded-[14px] bg-[#9FB0D0]/10 flex items-center justify-center">
                    <Settings className="w-6 h-6 text-[#9FB0D0]" />
                </div>
                <div>
                    <h1 className="text-2xl font-bold text-[#EAF0FF] font-heading">Settings</h1>
                    <p className="text-sm text-[#9FB0D0]">Manage your account preferences</p>
                </div>
            </div>

            {message.text && (
                <div className={`p-4 rounded-[10px] text-sm ${message.type === "error"
                        ? "bg-[#FF4D6D]/10 border border-[#FF4D6D]/30 text-[#FF4D6D]"
                        : "bg-[#22C55E]/10 border border-[#22C55E]/30 text-[#22C55E]"
                    }`}>
                    {message.text}
                </div>
            )}

            {/* Profile Section */}
            <div className="pl-card">
                <div className="p-5 border-b border-[rgba(45,226,230,0.1)] flex items-center gap-3">
                    <User className="w-5 h-5 text-[#9FB0D0]" />
                    <h2 className="font-semibold text-[#EAF0FF] font-heading">Profile</h2>
                </div>
                <form onSubmit={handleProfileSubmit} className="p-5 space-y-5">
                    <div>
                        <label htmlFor="name" className="block text-sm font-medium text-[#EAF0FF] mb-2">
                            Display name
                        </label>
                        <input
                            id="name"
                            type="text"
                            value={profile.name}
                            onChange={(e) => setProfile({ ...profile, name: e.target.value })}
                            className="w-full px-4 py-3 rounded-[14px] bg-[#0F1A2E] border border-[rgba(45,226,230,0.15)] text-[#EAF0FF] focus:outline-none focus:border-[#2DE2E6] focus:ring-1 focus:ring-[#2DE2E6] transition-colors"
                        />
                    </div>
                    <div>
                        <label htmlFor="email" className="block text-sm font-medium text-[#EAF0FF] mb-2">
                            Email address
                        </label>
                        <input
                            id="email"
                            type="email"
                            value={profile.email}
                            disabled
                            className="w-full px-4 py-3 rounded-[14px] bg-[#0B1220] border border-[rgba(45,226,230,0.1)] text-[#9FB0D0] cursor-not-allowed"
                        />
                        <p className="text-xs text-[#9FB0D0] mt-2">Email cannot be changed</p>
                    </div>
                    <Button
                        type="submit"
                        disabled={saving}
                        className="bg-[#2DE2E6] text-[#0B1220] hover:bg-[#2DE2E6]/90 font-medium rounded-[14px]"
                    >
                        {saving ? "Saving..." : "Save changes"}
                    </Button>
                </form>
            </div>

            {/* Password Section */}
            <div className="pl-card">
                <div className="p-5 border-b border-[rgba(45,226,230,0.1)] flex items-center gap-3">
                    <Key className="w-5 h-5 text-[#9FB0D0]" />
                    <h2 className="font-semibold text-[#EAF0FF] font-heading">Password</h2>
                </div>
                <form onSubmit={handlePasswordSubmit} className="p-5 space-y-5">
                    <div>
                        <label htmlFor="current" className="block text-sm font-medium text-[#EAF0FF] mb-2">
                            Current password
                        </label>
                        <input
                            id="current"
                            type="password"
                            placeholder="••••••••"
                            value={password.current}
                            onChange={(e) => setPassword({ ...password, current: e.target.value })}
                            className="w-full px-4 py-3 rounded-[14px] bg-[#0F1A2E] border border-[rgba(45,226,230,0.15)] text-[#EAF0FF] placeholder:text-[#9FB0D0]/50 focus:outline-none focus:border-[#2DE2E6] focus:ring-1 focus:ring-[#2DE2E6] transition-colors"
                        />
                    </div>
                    <div>
                        <label htmlFor="new" className="block text-sm font-medium text-[#EAF0FF] mb-2">
                            New password
                        </label>
                        <input
                            id="new"
                            type="password"
                            placeholder="Min. 8 characters"
                            value={password.new}
                            onChange={(e) => setPassword({ ...password, new: e.target.value })}
                            className="w-full px-4 py-3 rounded-[14px] bg-[#0F1A2E] border border-[rgba(45,226,230,0.15)] text-[#EAF0FF] placeholder:text-[#9FB0D0]/50 focus:outline-none focus:border-[#2DE2E6] focus:ring-1 focus:ring-[#2DE2E6] transition-colors"
                        />
                    </div>
                    <div>
                        <label htmlFor="confirm" className="block text-sm font-medium text-[#EAF0FF] mb-2">
                            Confirm new password
                        </label>
                        <input
                            id="confirm"
                            type="password"
                            placeholder="••••••••"
                            value={password.confirm}
                            onChange={(e) => setPassword({ ...password, confirm: e.target.value })}
                            className="w-full px-4 py-3 rounded-[14px] bg-[#0F1A2E] border border-[rgba(45,226,230,0.15)] text-[#EAF0FF] placeholder:text-[#9FB0D0]/50 focus:outline-none focus:border-[#2DE2E6] focus:ring-1 focus:ring-[#2DE2E6] transition-colors"
                        />
                    </div>
                    <Button
                        type="submit"
                        disabled={saving}
                        className="bg-[#2DE2E6] text-[#0B1220] hover:bg-[#2DE2E6]/90 font-medium rounded-[14px]"
                    >
                        {saving ? "Updating..." : "Update password"}
                    </Button>
                </form>
            </div>

            {/* Danger Zone */}
            <div className="pl-card border-[#FF4D6D]/30">
                <div className="p-5 border-b border-[#FF4D6D]/20 flex items-center gap-3">
                    <AlertTriangle className="w-5 h-5 text-[#FF4D6D]" />
                    <h2 className="font-semibold text-[#FF4D6D] font-heading">Danger Zone</h2>
                </div>
                <div className="p-5">
                    <p className="text-sm text-[#9FB0D0] mb-4">
                        Once you delete your account, there is no going back. This will permanently delete your account and all associated data.
                    </p>
                    <Button
                        variant="outline"
                        className="border-[#FF4D6D]/30 text-[#FF4D6D] hover:bg-[#FF4D6D]/10 rounded-[14px]"
                    >
                        Delete account
                    </Button>
                </div>
            </div>
        </div>
    );
}
