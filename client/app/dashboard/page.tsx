"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { getSites, Site } from "@/lib/api";
import { useAuth } from "@/lib/auth-context";
import { Globe, Plus, ArrowRight, AlertTriangle, Activity, FileText } from "lucide-react";
import { Button } from "@/components/ui/button";

export default function Dashboard() {
  const { user } = useAuth();
  const [sites, setSites] = useState<Site[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    async function fetchData() {
      try {
        const sitesData = await getSites();
        setSites(sitesData);
      } catch {
        // Handle silently - show empty state
      } finally {
        setLoading(false);
      }
    }
    fetchData();
  }, []);

  if (loading) {
    return (
      <div className="flex items-center justify-center py-20">
        <div className="text-[#9FB0D0]">Loading...</div>
      </div>
    );
  }

  // Empty state
  if (sites.length === 0) {
    return (
      <div className="max-w-md mx-auto py-20 text-center">
        <div className="w-16 h-16 rounded-full bg-[#121F36] border border-[rgba(45,226,230,0.2)] flex items-center justify-center mx-auto mb-6">
          <Globe className="w-8 h-8 text-[#2DE2E6]" />
        </div>
        <h1 className="text-2xl font-bold text-[#EAF0FF] font-heading mb-2">
          Welcome{user?.email ? `, ${user.email.split("@")[0]}` : ""}!
        </h1>
        <p className="text-[#9FB0D0] mb-8">
          Add your first site to start running SEO audits.
        </p>
        <Link href="/dashboard/sites/new">
          <Button className="bg-[#2DE2E6] text-[#0B1220] hover:bg-[#2DE2E6]/90 font-semibold rounded-[14px] gap-2">
            <Plus className="w-4 h-4" />
            Add your first site
          </Button>
        </Link>
      </div>
    );
  }

  return (
    <div className="space-y-6 px-4 sm:px-0">
      {/* Header */}
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div>
          <h1 className="text-2xl sm:text-3xl font-bold text-[#EAF0FF] font-heading">Dashboard</h1>
          <p className="text-sm text-[#9FB0D0] mt-1">Your SEO health overview</p>
        </div>
        <Link href="/dashboard/sites/new" className="w-full sm:w-auto">
          <Button className="w-full sm:w-auto bg-[#2DE2E6] text-[#0B1220] hover:bg-[#2DE2E6]/90 font-medium rounded-[14px] gap-2">
            <Plus className="w-4 h-4" />
            Add site
          </Button>
        </Link>
      </div>

      {/* Stats Grid */}
      <div className="grid grid-cols-2 lg:grid-cols-4 gap-3 sm:gap-4">
        <div className="pl-card p-4 sm:p-5">
          <div className="flex items-center gap-2 sm:gap-3 mb-2 sm:mb-3">
            <div className="w-8 h-8 sm:w-10 sm:h-10 rounded-[10px] bg-[#2DE2E6]/10 flex items-center justify-center flex-shrink-0">
              <Globe className="w-4 h-4 sm:w-5 sm:h-5 text-[#2DE2E6]" />
            </div>
          </div>
          <p className="text-xl sm:text-2xl font-bold text-[#EAF0FF] font-heading">{sites.length}</p>
          <p className="text-xs text-[#9FB0D0] mt-1">Sites monitored</p>
        </div>
        <div className="pl-card p-4 sm:p-5">
          <div className="flex items-center gap-2 sm:gap-3 mb-2 sm:mb-3">
            <div className="w-8 h-8 sm:w-10 sm:h-10 rounded-[10px] bg-[#22C55E]/10 flex items-center justify-center flex-shrink-0">
              <Activity className="w-4 h-4 sm:w-5 sm:h-5 text-[#22C55E]" />
            </div>
          </div>
          <p className="text-xl sm:text-2xl font-bold text-[#EAF0FF] font-heading">
            {sites.filter(s => s.status === "active").length}
          </p>
          <p className="text-xs text-[#9FB0D0] mt-1">Active</p>
        </div>
        <div className="pl-card p-4 sm:p-5">
          <div className="flex items-center gap-2 sm:gap-3 mb-2 sm:mb-3">
            <div className="w-8 h-8 sm:w-10 sm:h-10 rounded-[10px] bg-[#FFB020]/10 flex items-center justify-center flex-shrink-0">
              <AlertTriangle className="w-4 h-4 sm:w-5 sm:h-5 text-[#FFB020]" />
            </div>
          </div>
          <p className="text-xl sm:text-2xl font-bold text-[#EAF0FF] font-heading">0</p>
          <p className="text-xs text-[#9FB0D0] mt-1">Issues found</p>
        </div>
        <div className="pl-card p-4 sm:p-5">
          <div className="flex items-center gap-2 sm:gap-3 mb-2 sm:mb-3">
            <div className="w-8 h-8 sm:w-10 sm:h-10 rounded-[10px] bg-[#9FB0D0]/10 flex items-center justify-center flex-shrink-0">
              <FileText className="w-4 h-4 sm:w-5 sm:h-5 text-[#9FB0D0]" />
            </div>
          </div>
          <p className="text-xl sm:text-2xl font-bold text-[#EAF0FF] font-heading">0</p>
          <p className="text-xs text-[#9FB0D0] mt-1">Audits run</p>
        </div>
      </div>

      {/* Sites List */}
      <div className="pl-card overflow-hidden">
        <div className="p-4 sm:p-5 border-b border-[rgba(45,226,230,0.1)]">
          <h2 className="font-semibold text-[#EAF0FF] font-heading">Your Sites</h2>
        </div>
        <div className="divide-y divide-[rgba(45,226,230,0.1)]">
          {sites.map((site) => (
            <Link
              key={site.id}
              href={`/dashboard/sites/${site.id}`}
              className="flex flex-col sm:flex-row sm:items-center sm:justify-between p-4 sm:p-5 hover:bg-[#0F1A2E]/50 transition-colors gap-3 sm:gap-4"
            >
              <div className="flex items-center gap-3 sm:gap-4 min-w-0 flex-1">
                <div className="w-10 h-10 rounded-[10px] bg-[#121F36] flex items-center justify-center flex-shrink-0">
                  <Globe className="w-5 h-5 text-[#2DE2E6]" />
                </div>
                <div className="min-w-0 flex-1">
                  <p className="font-medium text-[#EAF0FF] truncate">{site.name}</p>
                  <p className="text-sm text-[#9FB0D0] font-mono truncate">{site.base_url}</p>
                </div>
              </div>
              <div className="flex items-center justify-between sm:justify-end gap-3 sm:gap-4">
                <span className={`px-2.5 py-1 rounded-full text-xs font-medium ${site.status === "active"
                    ? "bg-[#22C55E]/10 text-[#22C55E]"
                    : "bg-[#9FB0D0]/10 text-[#9FB0D0]"
                  }`}>
                  {site.status}
                </span>
                <ArrowRight className="w-5 h-5 text-[#9FB0D0] flex-shrink-0" />
              </div>
            </Link>
          ))}
        </div>
      </div>
    </div>
  );
}
