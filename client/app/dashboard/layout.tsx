"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { useState } from "react";
import { AuthProvider, useAuth } from "@/lib/auth-context";
import { Home, Globe, Settings, CreditCard, LogOut, Menu, X, Bell } from "lucide-react";

function Sidebar({ isOpen, onClose }: { isOpen: boolean; onClose: () => void }) {
    const pathname = usePathname();
    const { user, logout } = useAuth();

    const navigation = [
        { name: "Dashboard", href: "/dashboard", icon: Home },
        { name: "Sites", href: "/dashboard/sites", icon: Globe },
        { name: "Settings", href: "/dashboard/settings", icon: Settings },
        { name: "Billing", href: "/dashboard/billing", icon: CreditCard },
    ];

    return (
        <>
            {/* Mobile overlay */}
            {isOpen && (
                <div
                    className="fixed inset-0 bg-black/60 z-40 lg:hidden"
                    onClick={onClose}
                />
            )}

            {/* Sidebar */}
            <aside
                className={`fixed left-0 top-0 bottom-0 w-64 bg-[#0F1A2E] border-r border-[rgba(45,226,230,0.1)] flex flex-col z-50 transform transition-transform lg:translate-x-0 ${isOpen ? "translate-x-0" : "-translate-x-full"
                    }`}
            >
                {/* Logo */}
                <div className="h-16 flex items-center justify-between px-5 border-b border-[rgba(45,226,230,0.1)]">
                    <Link href="/dashboard" className="flex items-center gap-2">
                        <div className="w-8 h-8 rounded-lg bg-linear-to-br from-[#2DE2E6] to-[#2DE2E6]/60 flex items-center justify-center">
                            <svg className="w-5 h-5 text-[#0B1220]" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5">
                                <path d="M3 12h4l3-9 4 18 3-9h4" />
                            </svg>
                        </div>
                        <span className="font-heading text-lg font-semibold text-[#EAF0FF]">RankPulse</span>
                    </Link>
                    <button onClick={onClose} className="lg:hidden p-1 hover:bg-[#121F36] rounded-lg">
                        <X className="w-5 h-5 text-[#9FB0D0]" />
                    </button>
                </div>

                {/* Navigation */}
                <nav className="flex-1 px-3 py-4 space-y-1 overflow-y-auto">
                    {navigation.map((item) => {
                        const isActive = pathname === item.href || (item.href !== "/dashboard" && pathname?.startsWith(item.href));
                        const Icon = item.icon;
                        return (
                            <Link
                                key={item.name}
                                href={item.href}
                                onClick={onClose}
                                className={`flex items-center gap-3 px-3 py-2.5 rounded-[10px] text-sm transition-colors ${isActive
                                        ? "bg-[#2DE2E6]/10 text-[#2DE2E6]"
                                        : "text-[#9FB0D0] hover:bg-[#121F36] hover:text-[#EAF0FF]"
                                    }`}
                            >
                                <Icon className="w-5 h-5" />
                                {item.name}
                            </Link>
                        );
                    })}
                </nav>

                {/* User section */}
                <div className="p-3 border-t border-[rgba(45,226,230,0.1)]">
                    <div className="flex items-center gap-3 px-3 py-2 mb-2">
                        <div className="w-8 h-8 rounded-full bg-linear-to-br from-[#2DE2E6] to-[#22C55E] flex items-center justify-center text-[#0B1220] text-sm font-semibold">
                            {user?.email?.[0]?.toUpperCase() || "U"}
                        </div>
                        <div className="flex-1 min-w-0">
                            <p className="text-sm font-medium text-[#EAF0FF] truncate">
                                {user?.email || "User"}
                            </p>
                        </div>
                    </div>
                    <button
                        onClick={logout}
                        className="w-full flex items-center gap-3 px-3 py-2.5 rounded-[10px] text-sm text-[#9FB0D0] hover:bg-[#121F36] hover:text-[#EAF0FF] transition-colors"
                    >
                        <LogOut className="w-5 h-5" />
                        Log out
                    </button>
                </div>
            </aside>
        </>
    );
}

function DashboardLayoutContent({ children }: { children: React.ReactNode }) {
    const [sidebarOpen, setSidebarOpen] = useState(false);
    const { loading } = useAuth();

    if (loading) {
        return (
            <div className="min-h-screen flex items-center justify-center bg-[#0B1220]">
                <div className="text-[#9FB0D0]">Loading...</div>
            </div>
        );
    }

    return (
        <div className="min-h-screen bg-[#0B1220]">
            <Sidebar isOpen={sidebarOpen} onClose={() => setSidebarOpen(false)} />

            {/* Main Content */}
            <div className="lg:ml-64">
                {/* Top Bar */}
                <header className="h-16 bg-[#0F1A2E]/80 backdrop-blur-md border-b border-[rgba(45,226,230,0.1)] sticky top-0 z-30 flex items-center justify-between px-4 lg:px-6">
                    <button
                        onClick={() => setSidebarOpen(true)}
                        className="lg:hidden p-2 hover:bg-[#121F36] rounded-lg"
                    >
                        <Menu className="w-5 h-5 text-[#9FB0D0]" />
                    </button>
                    <div className="hidden lg:block" />
                    <div className="flex items-center gap-2">
                        <button className="p-2 hover:bg-[#121F36] rounded-lg">
                            <Bell className="w-5 h-5 text-[#9FB0D0]" />
                        </button>
                    </div>
                </header>

                {/* Page Content */}
                <main className="p-4 lg:p-6">
                    {children}
                </main>
            </div>
        </div>
    );
}

export default function DashboardLayout({ children }: { children: React.ReactNode }) {
    return (
        <AuthProvider>
            <DashboardLayoutContent>{children}</DashboardLayoutContent>
        </AuthProvider>
    );
}
