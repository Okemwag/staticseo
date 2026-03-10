"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { getSites, Site } from "@/lib/api";
import { Globe, Plus, ArrowRight, Search } from "lucide-react";
import { Button } from "@/components/ui/button";

export default function SitesPage() {
    const [sites, setSites] = useState<Site[]>([]);
    const [loading, setLoading] = useState(true);
    const [search, setSearch] = useState("");

    useEffect(() => {
        async function fetchData() {
            try {
                const sitesData = await getSites();
                setSites(sitesData);
            } catch {
                // Handle silently
            } finally {
                setLoading(false);
            }
        }
        fetchData();
    }, []);

    const filteredSites = sites.filter(site =>
        site.name.toLowerCase().includes(search.toLowerCase()) ||
        site.base_url.toLowerCase().includes(search.toLowerCase())
    );

    if (loading) {
        return (
            <div className="flex items-center justify-center py-20">
                <div className="text-[#9FB0D0]">Loading...</div>
            </div>
        );
    }

    return (
        <div className="space-y-6">
            {/* Header */}
            <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
                <div>
                    <h1 className="text-2xl font-bold text-[#EAF0FF] font-heading">Sites</h1>
                    <p className="text-sm text-[#9FB0D0] mt-1">{sites.length} site{sites.length !== 1 ? 's' : ''} monitored</p>
                </div>
                <Link href="/dashboard/sites/new">
                    <Button className="bg-[#2DE2E6] text-[#0B1220] hover:bg-[#2DE2E6]/90 font-medium rounded-[14px] gap-2">
                        <Plus className="w-4 h-4" />
                        Add site
                    </Button>
                </Link>
            </div>

            {/* Search */}
            <div className="relative">
                <Search className="absolute left-4 top-1/2 transform -translate-y-1/2 w-5 h-5 text-[#9FB0D0]" />
                <input
                    type="text"
                    placeholder="Search sites..."
                    value={search}
                    onChange={(e) => setSearch(e.target.value)}
                    className="w-full pl-12 pr-4 py-3 rounded-[14px] bg-[#121F36] border border-[rgba(45,226,230,0.15)] text-[#EAF0FF] placeholder:text-[#9FB0D0]/50 focus:outline-none focus:border-[#2DE2E6] focus:ring-1 focus:ring-[#2DE2E6] transition-colors"
                />
            </div>

            {/* Empty state */}
            {sites.length === 0 ? (
                <div className="text-center py-16">
                    <div className="w-16 h-16 rounded-full bg-[#121F36] border border-[rgba(45,226,230,0.2)] flex items-center justify-center mx-auto mb-6">
                        <Globe className="w-8 h-8 text-[#2DE2E6]" />
                    </div>
                    <h2 className="text-xl font-bold text-[#EAF0FF] font-heading mb-2">No sites yet</h2>
                    <p className="text-[#9FB0D0] mb-6">Add your first site to start monitoring.</p>
                    <Link href="/dashboard/sites/new">
                        <Button className="bg-[#2DE2E6] text-[#0B1220] hover:bg-[#2DE2E6]/90 font-semibold rounded-[14px] gap-2">
                            <Plus className="w-4 h-4" />
                            Add your first site
                        </Button>
                    </Link>
                </div>
            ) : (
                /* Sites Grid */
                <div className="grid md:grid-cols-2 lg:grid-cols-3 gap-4">
                    {filteredSites.map((site) => (
                        <Link
                            key={site.id}
                            href={`/dashboard/sites/${site.id}`}
                            className="pl-card p-5 hover:border-[rgba(45,226,230,0.3)] transition-colors group"
                        >
                            <div className="flex items-start justify-between mb-4">
                                <div className="w-10 h-10 rounded-[10px] bg-[#2DE2E6]/10 flex items-center justify-center">
                                    <Globe className="w-5 h-5 text-[#2DE2E6]" />
                                </div>
                                <span className={`px-2.5 py-1 rounded-full text-xs font-medium ${site.status === "active"
                                        ? "bg-[#22C55E]/10 text-[#22C55E]"
                                        : "bg-[#9FB0D0]/10 text-[#9FB0D0]"
                                    }`}>
                                    {site.status}
                                </span>
                            </div>
                            <h3 className="font-semibold text-[#EAF0FF] mb-1">{site.name}</h3>
                            <p className="text-sm text-[#9FB0D0] font-mono truncate mb-4">{site.base_url}</p>
                            <div className="flex items-center justify-between text-xs text-[#9FB0D0]">
                                <span>{site.business_type}</span>
                                <ArrowRight className="w-4 h-4 group-hover:translate-x-1 transition-transform" />
                            </div>
                        </Link>
                    ))}
                </div>
            )}

            {/* No search results */}
            {sites.length > 0 && filteredSites.length === 0 && (
                <div className="text-center py-12">
                    <p className="text-[#9FB0D0]">No sites match "{search}"</p>
                </div>
            )}
        </div>
    );
}
