"use client";

import Link from "next/link";
import { Button } from "@/components/ui/button";
import { CreditCard, Check, Zap, ArrowRight } from "lucide-react";

const plans = [
    {
        name: "Starter",
        price: "Free",
        period: "",
        description: "For individuals getting started",
        features: [
            "5 sites monitored",
            "Weekly audits",
            "Core Web Vitals",
            "Email reports",
        ],
        current: true,
    },
    {
        name: "Pro",
        price: "$49",
        period: "/month",
        description: "For growing teams",
        features: [
            "Unlimited sites",
            "Daily audits",
            "Priority support",
            "API access",
            "Team collaboration (5 users)",
            "Custom reports",
        ],
        current: false,
        recommended: true,
    },
    {
        name: "Enterprise",
        price: "Custom",
        period: "",
        description: "For large organizations",
        features: [
            "Everything in Pro",
            "Unlimited team members",
            "SSO / SAML",
            "Dedicated support",
            "SLA guarantee",
            "Custom integrations",
        ],
        current: false,
    },
];

export default function BillingPage() {
    return (
        <div className="space-y-8">
            {/* Header */}
            <div className="flex items-center gap-4">
                <div className="w-12 h-12 rounded-[14px] bg-[#FFB020]/10 flex items-center justify-center">
                    <CreditCard className="w-6 h-6 text-[#FFB020]" />
                </div>
                <div>
                    <h1 className="text-2xl font-bold text-[#EAF0FF] font-heading">Billing</h1>
                    <p className="text-sm text-[#9FB0D0]">Manage your subscription and payments</p>
                </div>
            </div>

            {/* Current Plan */}
            <div className="pl-card p-6">
                <div className="flex flex-col md:flex-row md:items-center md:justify-between gap-4">
                    <div>
                        <p className="text-xs font-mono text-[#2DE2E6] uppercase tracking-wider mb-1">Current Plan</p>
                        <h2 className="text-xl font-bold text-[#EAF0FF] font-heading">Starter</h2>
                        <p className="text-sm text-[#9FB0D0] mt-1">Free forever • 5 sites included</p>
                    </div>
                    <Link href="#plans">
                        <Button className="bg-[#2DE2E6] text-[#0B1220] hover:bg-[#2DE2E6]/90 font-medium rounded-[14px] gap-2">
                            <Zap className="w-4 h-4" />
                            Upgrade Plan
                        </Button>
                    </Link>
                </div>
            </div>

            {/* Plans */}
            <div id="plans">
                <h2 className="text-lg font-semibold text-[#EAF0FF] font-heading mb-6">Available Plans</h2>
                <div className="grid md:grid-cols-3 gap-6">
                    {plans.map((plan) => (
                        <div
                            key={plan.name}
                            className={`pl-card p-6 relative ${plan.recommended ? "border-[#2DE2E6]/50" : ""
                                }`}
                        >
                            {plan.recommended && (
                                <div className="absolute -top-3 left-1/2 -translate-x-1/2 px-3 py-1 bg-[#2DE2E6] text-[#0B1220] text-xs font-medium rounded-full">
                                    Recommended
                                </div>
                            )}
                            <div className="mb-6">
                                <h3 className="text-lg font-semibold text-[#EAF0FF] font-heading">{plan.name}</h3>
                                <p className="text-sm text-[#9FB0D0] mt-1">{plan.description}</p>
                            </div>
                            <div className="mb-6">
                                <span className="text-3xl font-bold text-[#EAF0FF] font-heading">{plan.price}</span>
                                <span className="text-[#9FB0D0]">{plan.period}</span>
                            </div>
                            <ul className="space-y-3 mb-6">
                                {plan.features.map((feature, i) => (
                                    <li key={i} className="flex items-start gap-3 text-sm">
                                        <Check className="w-5 h-5 text-[#22C55E] shrink-0" />
                                        <span className="text-[#9FB0D0]">{feature}</span>
                                    </li>
                                ))}
                            </ul>
                            {plan.current ? (
                                <Button
                                    disabled
                                    className="w-full bg-[#121F36] text-[#9FB0D0] rounded-[14px]"
                                >
                                    Current Plan
                                </Button>
                            ) : plan.name === "Enterprise" ? (
                                <Button
                                    variant="outline"
                                    className="w-full border-[rgba(45,226,230,0.3)] text-[#EAF0FF] hover:bg-[#121F36] rounded-[14px] gap-2"
                                >
                                    Contact Sales <ArrowRight className="w-4 h-4" />
                                </Button>
                            ) : (
                                <Button className="w-full bg-[#2DE2E6] text-[#0B1220] hover:bg-[#2DE2E6]/90 font-medium rounded-[14px] gap-2">
                                    Upgrade <ArrowRight className="w-4 h-4" />
                                </Button>
                            )}
                        </div>
                    ))}
                </div>
            </div>

            {/* Payment Method */}
            <div className="pl-card p-6">
                <h2 className="text-lg font-semibold text-[#EAF0FF] font-heading mb-4">Payment Method</h2>
                <p className="text-sm text-[#9FB0D0] mb-4">No payment method on file</p>
                <Button
                    variant="outline"
                    className="border-[rgba(45,226,230,0.3)] text-[#EAF0FF] hover:bg-[#121F36] rounded-[14px]"
                >
                    Add Payment Method
                </Button>
            </div>

            {/* Invoices */}
            <div className="pl-card p-6">
                <h2 className="text-lg font-semibold text-[#EAF0FF] font-heading mb-4">Invoices</h2>
                <p className="text-sm text-[#9FB0D0]">No invoices yet</p>
            </div>
        </div>
    );
}
