"use client";

import { useEffect, useState } from "react";
import { useParams, useRouter } from "next/navigation";
import Link from "next/link";
import { getSite, deleteSite, startAudit, getAuditRuns, Site, AuditRun } from "@/lib/api";
import { Button } from "@/components/ui/button";
import { ArrowLeft, Globe, Play, Trash2, ExternalLink, Calendar, MapPin, Briefcase, Clock, AlertTriangle, AlertCircle, Info } from "lucide-react";

export default function SiteDetailPage() {
    const params = useParams();
    const router = useRouter();
    const siteId = params.siteId as string;

    const [site, setSite] = useState<Site | null>(null);
    const [runs, setRuns] = useState<AuditRun[]>([]);
    const [loading, setLoading] = useState(true);
    const [startingAudit, setStartingAudit] = useState(false);
    const [deleting, setDeleting] = useState(false);

    useEffect(() => {
        async function fetchData() {
            try {
                const [siteData, runsData] = await Promise.all([
                    getSite(siteId),
                    getAuditRuns(siteId).catch(() => [])
                ]);
                setSite(siteData);
                setRuns(runsData || []);
            } catch {
                router.push("/dashboard/sites");
            } finally {
                setLoading(false);
            }
        }
        fetchData();
    }, [siteId, router]);

    const handleStartAudit = async () => {
        setStartingAudit(true);
        try {
            const newRun = await startAudit(siteId);
            setRuns([newRun, ...runs]);
        } catch {
            // Handle error
        } finally {
            setStartingAudit(false);
        }
    };

    const handleDelete = async () => {
        if (!confirm("Are you sure you want to delete this site?")) return;
        setDeleting(true);
        try {
            await deleteSite(siteId);
            router.push("/dashboard/sites");
        } catch {
            setDeleting(false);
        }
    };

    if (loading) {
        return (
            <div className="flex items-center justify-center py-20">
                <div className="text-[#9FB0D0]">Loading...</div>
            </div>
        );
    }

    if (!site) return null;

    return (
        <div className="space-y-6">
            {/* Back link */}
            <Link
                href="/dashboard/sites"
                className="inline-flex items-center gap-2 text-[#9FB0D0] hover:text-[#EAF0FF] transition-colors"
            >
                <ArrowLeft className="w-4 h-4" />
                <span className="text-sm">Back to sites</span>
            </Link>

            {/* Header */}
            <div className="flex flex-col lg:flex-row lg:items-start lg:justify-between gap-6">
                <div className="flex items-start gap-4">
                    <div className="w-14 h-14 rounded-[14px] bg-[#2DE2E6]/10 flex items-center justify-center">
                        <Globe className="w-7 h-7 text-[#2DE2E6]" />
                    </div>
                    <div>
                        <div className="flex items-center gap-3 mb-1">
                            <h1 className="text-2xl font-bold text-[#EAF0FF] font-heading">{site.name}</h1>
                            <span className={`px-2.5 py-1 rounded-full text-xs font-medium ${site.status === "active"
                                    ? "bg-[#22C55E]/10 text-[#22C55E]"
                                    : "bg-[#9FB0D0]/10 text-[#9FB0D0]"
                                }`}>
                                {site.status}
                            </span>
                        </div>
                        <a
                            href={site.base_url}
                            target="_blank"
                            rel="noopener noreferrer"
                            className="inline-flex items-center gap-1 text-sm text-[#9FB0D0] font-mono hover:text-[#2DE2E6] transition-colors"
                        >
                            {site.base_url}
                            <ExternalLink className="w-3 h-3" />
                        </a>
                    </div>
                </div>
                <div className="flex gap-3">
                    <Button
                        onClick={handleStartAudit}
                        disabled={startingAudit}
                        className="bg-[#2DE2E6] text-[#0B1220] hover:bg-[#2DE2E6]/90 font-medium rounded-[14px] gap-2"
                    >
                        <Play className="w-4 h-4" />
                        {startingAudit ? "Starting..." : "Run Audit"}
                    </Button>
                    <Button
                        onClick={handleDelete}
                        disabled={deleting}
                        variant="outline"
                        className="border-[#FF4D6D]/30 text-[#FF4D6D] hover:bg-[#FF4D6D]/10 rounded-[14px] gap-2"
                    >
                        <Trash2 className="w-4 h-4" />
                        {deleting ? "Deleting..." : "Delete"}
                    </Button>
                </div>
            </div>

            {/* Site Info */}
            <div className="grid md:grid-cols-4 gap-4">
                <div className="pl-card p-4 flex items-center gap-3">
                    <div className="w-10 h-10 rounded-[10px] bg-[#9FB0D0]/10 flex items-center justify-center">
                        <Briefcase className="w-5 h-5 text-[#9FB0D0]" />
                    </div>
                    <div>
                        <p className="text-xs text-[#9FB0D0]">Business Type</p>
                        <p className="text-sm font-medium text-[#EAF0FF] capitalize">{site.business_type}</p>
                    </div>
                </div>
                <div className="pl-card p-4 flex items-center gap-3">
                    <div className="w-10 h-10 rounded-[10px] bg-[#9FB0D0]/10 flex items-center justify-center">
                        <MapPin className="w-5 h-5 text-[#9FB0D0]" />
                    </div>
                    <div>
                        <p className="text-xs text-[#9FB0D0]">Target Country</p>
                        <p className="text-sm font-medium text-[#EAF0FF]">{site.country}</p>
                    </div>
                </div>
                <div className="pl-card p-4 flex items-center gap-3">
                    <div className="w-10 h-10 rounded-[10px] bg-[#9FB0D0]/10 flex items-center justify-center">
                        <Calendar className="w-5 h-5 text-[#9FB0D0]" />
                    </div>
                    <div>
                        <p className="text-xs text-[#9FB0D0]">Created</p>
                        <p className="text-sm font-medium text-[#EAF0FF]">
                            {new Date(site.created_at).toLocaleDateString()}
                        </p>
                    </div>
                </div>
                <div className="pl-card p-4 flex items-center gap-3">
                    <div className="w-10 h-10 rounded-[10px] bg-[#9FB0D0]/10 flex items-center justify-center">
                        <Clock className="w-5 h-5 text-[#9FB0D0]" />
                    </div>
                    <div>
                        <p className="text-xs text-[#9FB0D0]">Last Audit</p>
                        <p className="text-sm font-medium text-[#EAF0FF]">
                            {site.last_audit_at ? new Date(site.last_audit_at).toLocaleDateString() : "Never"}
                        </p>
                    </div>
                </div>
            </div>

            {/* Audit Runs */}
            <div className="pl-card">
                <div className="p-5 border-b border-[rgba(45,226,230,0.1)]">
                    <h2 className="font-semibold text-[#EAF0FF] font-heading">Audit History</h2>
                </div>
                {runs && runs.length === 0 ? (
                    <div className="text-center py-12">
                        <div className="w-12 h-12 rounded-full bg-[#121F36] border border-[rgba(45,226,230,0.2)] flex items-center justify-center mx-auto mb-4">
                            <Play className="w-5 h-5 text-[#9FB0D0]" />
                        </div>
                        <p className="text-[#9FB0D0] mb-4">No audits run yet</p>
                        <Button
                            onClick={handleStartAudit}
                            disabled={startingAudit}
                            className="bg-[#2DE2E6] text-[#0B1220] hover:bg-[#2DE2E6]/90 font-medium rounded-[14px] gap-2"
                        >
                            <Play className="w-4 h-4" />
                            Run your first audit
                        </Button>
                    </div>
                ) : (
                    <div className="divide-y divide-[rgba(45,226,230,0.1)]">
                        {runs && runs.map((run) => (
                            <div key={run.id} className="flex items-center justify-between p-5">
                                <div className="flex items-center gap-4">
                                    <div className={`w-2 h-2 rounded-full ${run.status === "completed" ? "bg-[#22C55E]" :
                                            run.status === "running" ? "bg-[#FFB020] animate-pulse" :
                                                "bg-[#9FB0D0]"
                                        }`} />
                                    <div>
                                        <p className="font-medium text-[#EAF0FF]">
                                            {new Date(run.created_at).toLocaleString()}
                                        </p>
                                        <p className="text-sm text-[#9FB0D0] capitalize">{run.status}</p>
                                    </div>
                                </div>
                                <div className="flex gap-2">
                                    {run.status === "completed" && (
                                        <>
                                            <Button
                                                variant="outline"
                                                size="sm"
                                                onClick={async () => {
                                                    try {
                                                        const token = localStorage.getItem('access_token');
                                                        const response = await fetch(
                                                            `${process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080'}/v1/sites/${siteId}/runs/${run.id}/report`,
                                                            {
                                                                headers: {
                                                                    'Authorization': `Bearer ${token}`
                                                                }
                                                            }
                                                        );
                                                        if (response.ok) {
                                                            const html = await response.text();
                                                            const newWindow = window.open('', '_blank');
                                                            if (newWindow) {
                                                                newWindow.document.write(html);
                                                                newWindow.document.close();
                                                            }
                                                        } else {
                                                            alert('Failed to load report. Please try again.');
                                                        }
                                                    } catch (error) {
                                                        console.error('Failed to load report:', error);
                                                        alert('Failed to load report. Please try again.');
                                                    }
                                                }}
                                                className="border-[rgba(45,226,230,0.3)] text-[#9FB0D0] hover:text-[#EAF0FF] rounded-[10px]"
                                            >
                                                View Report
                                            </Button>
                                            <Button
                                                variant="outline"
                                                size="sm"
                                                onClick={async () => {
                                                    try {
                                                        const token = localStorage.getItem('access_token');
                                                        const response = await fetch(
                                                            `${process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080'}/v1/sites/${siteId}/runs/${run.id}/report?format=pdf`,
                                                            {
                                                                headers: {
                                                                    'Authorization': `Bearer ${token}`
                                                                }
                                                            }
                                                        );
                                                        if (response.ok) {
                                                            const html = await response.text();
                                                            const newWindow = window.open('', '_blank');
                                                            if (newWindow) {
                                                                newWindow.document.write(html);
                                                                newWindow.document.close();
                                                                // Trigger print dialog after a short delay
                                                                setTimeout(() => {
                                                                    newWindow.print();
                                                                }, 500);
                                                            }
                                                        } else {
                                                            alert('Failed to load report. Please try again.');
                                                        }
                                                    } catch (error) {
                                                        console.error('Failed to load report:', error);
                                                        alert('Failed to load report. Please try again.');
                                                    }
                                                }}
                                                className="border-[rgba(45,226,230,0.3)] text-[#9FB0D0] hover:text-[#EAF0FF] rounded-[10px]"
                                            >
                                                Print Report
                                            </Button>
                                        </>
                                    )}
                                    {run.status !== "completed" && (
                                        <Button
                                            variant="outline"
                                            size="sm"
                                            disabled
                                            className="border-[rgba(45,226,230,0.3)] text-[#9FB0D0] rounded-[10px] opacity-50"
                                        >
                                            {run.status === "running" ? "Processing..." : "View Report"}
                                        </Button>
                                    )}
                                </div>
                            </div>
                        ))}
                    </div>
                )}
            </div>
        </div>
    );
}
