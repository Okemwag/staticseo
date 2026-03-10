"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import Link from "next/link";
import { createSite } from "@/lib/api";
import { Button } from "@/components/ui/button";
import { ArrowLeft, Globe } from "lucide-react";

const businessTypes = [
    { value: "ecommerce", label: "E-commerce" },
    { value: "saas", label: "SaaS" },
    { value: "blog", label: "Blog / Content" },
    { value: "agency", label: "Agency" },
    { value: "local", label: "Local Business" },
    { value: "other", label: "Other" },
];

const countries = [
    { value: "US", label: "United States" },
    { value: "GB", label: "United Kingdom" },
    { value: "CA", label: "Canada" },
    { value: "AU", label: "Australia" },
    { value: "DE", label: "Germany" },
    { value: "FR", label: "France" },
];

export default function NewSitePage() {
    const router = useRouter();
    const [loading, setLoading] = useState(false);
    const [error, setError] = useState("");
    const [formData, setFormData] = useState({
        name: "",
        base_url: "",
        business_type: "",
        country: "",
    });

    const handleSubmit = async (e: React.FormEvent) => {
        e.preventDefault();
        setLoading(true);
        setError("");

        try {
            await createSite(
                formData.base_url,
                formData.name,
                formData.business_type,
                formData.country
            );
            router.push("/dashboard/sites");
        } catch (err) {
            setError(err instanceof Error ? err.message : "Failed to create site");
        } finally {
            setLoading(false);
        }
    };

    const handleChange = (e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>) => {
        setFormData((prev) => ({
            ...prev,
            [e.target.name]: e.target.value,
        }));
    };

    return (
        <div className="max-w-xl mx-auto py-8">
            {/* Back link */}
            <Link
                href="/dashboard/sites"
                className="inline-flex items-center gap-2 text-[#9FB0D0] hover:text-[#EAF0FF] transition-colors mb-8"
            >
                <ArrowLeft className="w-4 h-4" />
                <span className="text-sm">Back to sites</span>
            </Link>

            {/* Header */}
            <div className="flex items-center gap-4 mb-8">
                <div className="w-12 h-12 rounded-[12px] bg-[#2DE2E6]/10 flex items-center justify-center">
                    <Globe className="w-6 h-6 text-[#2DE2E6]" />
                </div>
                <div>
                    <h1 className="text-2xl font-bold text-[#EAF0FF] font-heading">Add a new site</h1>
                    <p className="text-sm text-[#9FB0D0]">Start monitoring your website's SEO health</p>
                </div>
            </div>

            {error && (
                <div className="p-4 mb-6 rounded-[10px] bg-[#FF4D6D]/10 border border-[#FF4D6D]/30 text-[#FF4D6D] text-sm">
                    {error}
                </div>
            )}

            <form onSubmit={handleSubmit} className="space-y-6">
                <div className="pl-card p-6 space-y-5">
                    <div>
                        <label htmlFor="name" className="block text-sm font-medium text-[#EAF0FF] mb-2">
                            Site name
                        </label>
                        <input
                            id="name"
                            name="name"
                            type="text"
                            placeholder="My Website"
                            value={formData.name}
                            onChange={handleChange}
                            required
                            className="w-full px-4 py-3 rounded-[14px] bg-[#0F1A2E] border border-[rgba(45,226,230,0.15)] text-[#EAF0FF] placeholder:text-[#9FB0D0]/50 focus:outline-none focus:border-[#2DE2E6] focus:ring-1 focus:ring-[#2DE2E6] transition-colors"
                        />
                    </div>

                    <div>
                        <label htmlFor="base_url" className="block text-sm font-medium text-[#EAF0FF] mb-2">
                            Website URL
                        </label>
                        <input
                            id="base_url"
                            name="base_url"
                            type="url"
                            placeholder="https://example.com"
                            value={formData.base_url}
                            onChange={handleChange}
                            required
                            className="w-full px-4 py-3 rounded-[14px] bg-[#0F1A2E] border border-[rgba(45,226,230,0.15)] text-[#EAF0FF] placeholder:text-[#9FB0D0]/50 focus:outline-none focus:border-[#2DE2E6] focus:ring-1 focus:ring-[#2DE2E6] transition-colors font-mono text-sm"
                        />
                    </div>

                    <div>
                        <label htmlFor="business_type" className="block text-sm font-medium text-[#EAF0FF] mb-2">
                            Business type
                        </label>
                        <select
                            id="business_type"
                            name="business_type"
                            value={formData.business_type}
                            onChange={handleChange}
                            required
                            className="w-full px-4 py-3 rounded-[14px] bg-[#0F1A2E] border border-[rgba(45,226,230,0.15)] text-[#EAF0FF] focus:outline-none focus:border-[#2DE2E6] focus:ring-1 focus:ring-[#2DE2E6] transition-colors"
                        >
                            <option value="" disabled>Select type...</option>
                            {businessTypes.map((type) => (
                                <option key={type.value} value={type.value}>
                                    {type.label}
                                </option>
                            ))}
                        </select>
                    </div>

                    <div>
                        <label htmlFor="country" className="block text-sm font-medium text-[#EAF0FF] mb-2">
                            Target country
                        </label>
                        <select
                            id="country"
                            name="country"
                            value={formData.country}
                            onChange={handleChange}
                            required
                            className="w-full px-4 py-3 rounded-[14px] bg-[#0F1A2E] border border-[rgba(45,226,230,0.15)] text-[#EAF0FF] focus:outline-none focus:border-[#2DE2E6] focus:ring-1 focus:ring-[#2DE2E6] transition-colors"
                        >
                            <option value="" disabled>Select country...</option>
                            {countries.map((country) => (
                                <option key={country.value} value={country.value}>
                                    {country.label}
                                </option>
                            ))}
                        </select>
                    </div>
                </div>

                <Button
                    type="submit"
                    disabled={loading}
                    className="w-full bg-[#2DE2E6] text-[#0B1220] hover:bg-[#2DE2E6]/90 font-semibold rounded-[14px] py-6 text-base"
                >
                    {loading ? "Creating..." : "Create site"}
                </Button>
            </form>
        </div>
    );
}
