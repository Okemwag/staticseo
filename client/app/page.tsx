'use client'

import Link from 'next/link'
import { Button } from '@/components/ui/button'
import { ArrowRight, AlertTriangle, AlertCircle, Info, ChevronRight, Zap, Target, BarChart3, Search, FileText, Bell } from 'lucide-react'
import Header from '@/components/header'
import Footer from '@/components/footer'

// Mock audit data for demo panel
const auditIssues = [
  {
    severity: 'critical',
    type: 'Missing meta description',
    url: '/products/summer-sale',
    impact: 'High',
    fix: 'Add unique meta description (150-160 chars)'
  },
  {
    severity: 'warning',
    type: 'Slow LCP (4.2s)',
    url: '/blog/seo-guide-2024',
    impact: 'Medium',
    fix: 'Optimize hero image, defer non-critical CSS'
  },
  {
    severity: 'info',
    type: 'Missing alt text',
    url: '/about',
    impact: 'Low',
    fix: 'Add descriptive alt attributes to 3 images'
  }
]

function SeverityIcon({ severity }: { severity: string }) {
  switch (severity) {
    case 'critical':
      return <AlertTriangle className="w-4 h-4 text-[#FF4D6D]" />
    case 'warning':
      return <AlertCircle className="w-4 h-4 text-[#FFB020]" />
    default:
      return <Info className="w-4 h-4 text-[#2DE2E6]" />
  }
}

export default function Home() {
  return (
    <>
      <Header />
      <main className="min-h-screen bg-[#0B1220] micro-grid">
        {/* Hero Section - Asymmetric Layout */}
        <section className="pt-32 pb-20 px-6">
          <div className="max-w-7xl mx-auto">
            <div className="grid lg:grid-cols-12 gap-12 items-start">
              {/* Left - Editorial copy */}
              <div className="lg:col-span-5 lg:sticky lg:top-32">
                <div className="inline-flex items-center gap-2 px-3 py-1.5 rounded-full bg-[#121F36] border border-[rgba(45,226,230,0.2)] mb-6 impact-badge">
                  <span className="w-2 h-2 rounded-full bg-[#22C55E] animate-pulse" />
                  <span className="text-xs font-mono text-[#9FB0D0]">v2.4 — Schema validation live</span>
                </div>

                <h1 className="text-4xl md:text-5xl lg:text-6xl font-bold text-[#EAF0FF] leading-[1.1] mb-6 font-heading">
                  SEO diagnostics for teams who{' '}
                  <span className="pulse-underline">ship</span>
                </h1>

                <p className="text-lg text-[#9FB0D0] leading-relaxed mb-8 max-w-md">
                  Continuous audits that surface crawlability issues, indexing gaps, and Core Web Vitals failures—before they hurt rankings.
                </p>

                <div className="flex flex-wrap gap-4">
                  <Link href="/signup">
                    <Button className="bg-[#2DE2E6] text-[#0B1220] hover:bg-[#2DE2E6]/90 font-semibold rounded-[14px] px-6 py-6 text-base gap-2">
                      Start Free Audit <ArrowRight className="w-4 h-4" />
                    </Button>
                  </Link>
                  <Link href="#how-it-works">
                    <Button variant="outline" className="border-[rgba(45,226,230,0.3)] text-[#EAF0FF] hover:bg-[#121F36] rounded-[14px] px-6 py-6 text-base">
                      See How It Works
                    </Button>
                  </Link>
                </div>

                <div className="mt-10 flex items-center gap-6 text-sm text-[#9FB0D0]">
                  <span className="flex items-center gap-2">
                    <svg className="w-4 h-4 text-[#22C55E]" fill="currentColor" viewBox="0 0 20 20"><path fillRule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clipRule="evenodd" /></svg>
                    No credit card
                  </span>
                  <span className="flex items-center gap-2">
                    <svg className="w-4 h-4 text-[#22C55E]" fill="currentColor" viewBox="0 0 20 20"><path fillRule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clipRule="evenodd" /></svg>
                    5 sites free
                  </span>
                </div>
              </div>

              {/* Right - Demo Panel (offset, cropped effect) */}
              <div className="lg:col-span-7 lg:translate-x-8">
                <div className="pl-card p-6 relative overflow-hidden">
                  {/* Header */}
                  <div className="flex items-center justify-between mb-6">
                    <div>
                      <p className="text-xs font-mono text-[#9FB0D0] mb-1">AUDIT REPORT</p>
                      <h3 className="text-lg font-semibold text-[#EAF0FF] font-heading">example.com</h3>
                    </div>
                    <div className="flex items-center gap-3">
                      <div className="text-right">
                        <p className="text-2xl font-bold text-[#EAF0FF] font-heading">67</p>
                        <p className="text-xs text-[#9FB0D0]">Health Score</p>
                      </div>
                      <div className="w-12 h-12 rounded-full border-4 border-[#FFB020] flex items-center justify-center">
                        <span className="text-xs font-mono text-[#FFB020]">B</span>
                      </div>
                    </div>
                  </div>

                  {/* Stats row */}
                  <div className="grid grid-cols-4 gap-4 mb-6 p-4 bg-[#0F1A2E] rounded-[10px]">
                    <div className="text-center">
                      <p className="text-xl font-bold text-[#FF4D6D] font-heading">3</p>
                      <p className="text-xs text-[#9FB0D0]">Critical</p>
                    </div>
                    <div className="text-center border-l border-[rgba(45,226,230,0.1)]">
                      <p className="text-xl font-bold text-[#FFB020] font-heading">12</p>
                      <p className="text-xs text-[#9FB0D0]">Warnings</p>
                    </div>
                    <div className="text-center border-l border-[rgba(45,226,230,0.1)]">
                      <p className="text-xl font-bold text-[#2DE2E6] font-heading">847</p>
                      <p className="text-xs text-[#9FB0D0]">Pages</p>
                    </div>
                    <div className="text-center border-l border-[rgba(45,226,230,0.1)]">
                      <p className="text-xl font-bold text-[#22C55E] font-heading">2.1s</p>
                      <p className="text-xs text-[#9FB0D0]">Avg LCP</p>
                    </div>
                  </div>

                  {/* Issues list */}
                  <div className="space-y-3">
                    <p className="text-xs font-mono text-[#9FB0D0] uppercase tracking-wider">Top Issues</p>
                    {auditIssues.map((issue, i) => (
                      <div
                        key={i}
                        className={`p-4 bg-[#0F1A2E] rounded-[10px] ${issue.severity === 'critical' ? 'issue-critical' :
                            issue.severity === 'warning' ? 'issue-warning' : 'issue-info'
                          }`}
                      >
                        <div className="flex items-start justify-between gap-4">
                          <div className="flex items-start gap-3">
                            <SeverityIcon severity={issue.severity} />
                            <div>
                              <p className="text-sm font-medium text-[#EAF0FF]">{issue.type}</p>
                              <p className="text-xs font-mono text-[#9FB0D0] mt-1">{issue.url}</p>
                            </div>
                          </div>
                          <span className={`px-2 py-1 rounded text-xs font-mono ${issue.severity === 'critical' ? 'bg-[#FF4D6D]/10 text-[#FF4D6D]' :
                              issue.severity === 'warning' ? 'bg-[#FFB020]/10 text-[#FFB020]' :
                                'bg-[#2DE2E6]/10 text-[#2DE2E6]'
                            }`}>
                            {issue.impact}
                          </span>
                        </div>
                        <div className="mt-3 flex items-center gap-2 text-xs text-[#9FB0D0]">
                          <Zap className="w-3 h-3 text-[#2DE2E6]" />
                          <span>{issue.fix}</span>
                        </div>
                      </div>
                    ))}
                  </div>

                  {/* Decorative gradient fade */}
                  <div className="absolute bottom-0 left-0 right-0 h-20 bg-linear-to-t from-[#121F36] to-transparent pointer-events-none" />
                </div>
              </div>
            </div>
          </div>
        </section>

        {/* Pulse line divider */}
        <div className="h-px bg-linear-to-r from-transparent via-[#2DE2E6]/30 to-transparent max-w-4xl mx-auto" />

        {/* Features Section - 3 Blocks */}
        <section id="features" className="py-24 px-6">
          <div className="max-w-7xl mx-auto">
            <div className="max-w-xl mb-16">
              <p className="text-xs font-mono text-[#2DE2E6] uppercase tracking-wider mb-3">Capabilities</p>
              <h2 className="text-3xl md:text-4xl font-bold text-[#EAF0FF] font-heading mb-4">
                Built for SEO engineers
              </h2>
              <p className="text-[#9FB0D0] leading-relaxed">
                Not another dashboard with vanity metrics. RankPulse surfaces the issues that actually block discovery.
              </p>
            </div>

            <div className="grid md:grid-cols-3 gap-6">
              {/* Feature 1 */}
              <div className="pl-card p-8 group hover:border-[rgba(45,226,230,0.3)] transition-colors">
                <div className="w-12 h-12 rounded-[12px] bg-[#2DE2E6]/10 flex items-center justify-center mb-6 group-hover:bg-[#2DE2E6]/20 transition-colors">
                  <Search className="w-6 h-6 text-[#2DE2E6]" />
                </div>
                <h3 className="text-xl font-semibold text-[#EAF0FF] font-heading mb-3">Crawl Intelligence</h3>
                <p className="text-[#9FB0D0] text-sm leading-relaxed mb-4">
                  Headless Chrome rendering catches what Googlebot sees—including JS-rendered content, lazy-loaded images, and client-side redirects.
                </p>
                <Link href="#" className="inline-flex items-center gap-1 text-sm text-[#2DE2E6] font-medium">
                  Learn more <ChevronRight className="w-4 h-4" />
                </Link>
              </div>

              {/* Feature 2 */}
              <div className="pl-card p-8 group hover:border-[rgba(45,226,230,0.3)] transition-colors">
                <div className="w-12 h-12 rounded-[12px] bg-[#FFB020]/10 flex items-center justify-center mb-6 group-hover:bg-[#FFB020]/20 transition-colors">
                  <Target className="w-6 h-6 text-[#FFB020]" />
                </div>
                <h3 className="text-xl font-semibold text-[#EAF0FF] font-heading mb-3">Issue Prioritization</h3>
                <p className="text-[#9FB0D0] text-sm leading-relaxed mb-4">
                  ML-ranked issues by estimated impact. Fix the 3 things that matter, not 300 that don't. Effort vs. impact scoring included.
                </p>
                <Link href="#" className="inline-flex items-center gap-1 text-sm text-[#2DE2E6] font-medium">
                  Learn more <ChevronRight className="w-4 h-4" />
                </Link>
              </div>

              {/* Feature 3 */}
              <div className="pl-card p-8 group hover:border-[rgba(45,226,230,0.3)] transition-colors">
                <div className="w-12 h-12 rounded-[12px] bg-[#22C55E]/10 flex items-center justify-center mb-6 group-hover:bg-[#22C55E]/20 transition-colors">
                  <BarChart3 className="w-6 h-6 text-[#22C55E]" />
                </div>
                <h3 className="text-xl font-semibold text-[#EAF0FF] font-heading mb-3">Historical Trends</h3>
                <p className="text-[#9FB0D0] text-sm leading-relaxed mb-4">
                  Track Core Web Vitals, indexation rates, and issue counts over time. Correlate SEO changes with ranking shifts.
                </p>
                <Link href="#" className="inline-flex items-center gap-1 text-sm text-[#2DE2E6] font-medium">
                  Learn more <ChevronRight className="w-4 h-4" />
                </Link>
              </div>
            </div>
          </div>
        </section>

        {/* How It Works */}
        <section id="how-it-works" className="py-24 px-6 bg-[#0F1A2E]/50">
          <div className="max-w-7xl mx-auto">
            <div className="max-w-xl mx-auto text-center mb-16">
              <p className="text-xs font-mono text-[#2DE2E6] uppercase tracking-wider mb-3">Process</p>
              <h2 className="text-3xl md:text-4xl font-bold text-[#EAF0FF] font-heading mb-4">
                Three steps to healthier SEO
              </h2>
            </div>

            <div className="grid md:grid-cols-3 gap-8">
              <div className="text-center">
                <div className="w-16 h-16 rounded-full bg-[#121F36] border border-[rgba(45,226,230,0.2)] flex items-center justify-center mx-auto mb-6">
                  <span className="text-2xl font-bold text-[#2DE2E6] font-heading">1</span>
                </div>
                <h3 className="text-lg font-semibold text-[#EAF0FF] font-heading mb-2">Connect your site</h3>
                <p className="text-sm text-[#9FB0D0]">Add your domain. We start crawling within 60 seconds—no code changes required.</p>
              </div>

              <div className="text-center">
                <div className="w-16 h-16 rounded-full bg-[#121F36] border border-[rgba(45,226,230,0.2)] flex items-center justify-center mx-auto mb-6">
                  <span className="text-2xl font-bold text-[#2DE2E6] font-heading">2</span>
                </div>
                <h3 className="text-lg font-semibold text-[#EAF0FF] font-heading mb-2">Get your diagnosis</h3>
                <p className="text-sm text-[#9FB0D0]">Receive a prioritized list of issues with fix recommendations and expected impact.</p>
              </div>

              <div className="text-center">
                <div className="w-16 h-16 rounded-full bg-[#121F36] border border-[rgba(45,226,230,0.2)] flex items-center justify-center mx-auto mb-6">
                  <span className="text-2xl font-bold text-[#2DE2E6] font-heading">3</span>
                </div>
                <h3 className="text-lg font-semibold text-[#EAF0FF] font-heading mb-2">Track improvements</h3>
                <p className="text-sm text-[#9FB0D0]">Monitor fixes, set alerts, and watch your health score climb over time.</p>
              </div>
            </div>
          </div>
        </section>

        {/* Testimonial */}
        <section className="py-24 px-6">
          <div className="max-w-4xl mx-auto">
            <div className="pl-card p-10 md:p-14 relative">
              <svg className="absolute top-8 left-8 w-12 h-12 text-[#2DE2E6]/20" fill="currentColor" viewBox="0 0 24 24">
                <path d="M14.017 21v-7.391c0-5.704 3.731-9.57 8.983-10.609l.995 2.151c-2.432.917-3.995 3.638-3.995 5.849h4v10h-9.983zm-14.017 0v-7.391c0-5.704 3.748-9.57 9-10.609l.996 2.151c-2.433.917-3.996 3.638-3.996 5.849h3.983v10h-9.983z" />
              </svg>
              <blockquote className="text-xl md:text-2xl text-[#EAF0FF] leading-relaxed mb-8 pl-0 md:pl-8">
                "RankPulse caught a canonical loop that was bleeding 40% of our crawl budget. Fixed it in a day, saw indexation improve within a week."
              </blockquote>
              <div className="flex items-center gap-4 pl-0 md:pl-8">
                <div className="w-12 h-12 rounded-full bg-linear-to-br from-[#2DE2E6] to-[#22C55E]" />
                <div>
                  <p className="font-semibold text-[#EAF0FF]">Sarah Chen</p>
                  <p className="text-sm text-[#9FB0D0]">Head of SEO, TechCorp</p>
                </div>
              </div>
            </div>
          </div>
        </section>

        {/* Pricing Teaser */}
        <section id="pricing" className="py-24 px-6 bg-[#0F1A2E]/50">
          <div className="max-w-7xl mx-auto">
            <div className="grid lg:grid-cols-2 gap-12 items-center">
              <div>
                <p className="text-xs font-mono text-[#2DE2E6] uppercase tracking-wider mb-3">Pricing</p>
                <h2 className="text-3xl md:text-4xl font-bold text-[#EAF0FF] font-heading mb-4">
                  Start free, scale as you grow
                </h2>
                <p className="text-[#9FB0D0] leading-relaxed mb-8">
                  Monitor 5 sites with core features at no cost. Upgrade for unlimited sites, team access, and advanced integrations.
                </p>
                <div className="flex flex-wrap gap-4">
                  <Link href="/signup">
                    <Button className="bg-[#2DE2E6] text-[#0B1220] hover:bg-[#2DE2E6]/90 font-semibold rounded-[14px] px-6 py-6 text-base">
                      Start Free
                    </Button>
                  </Link>
                  <Link href="/pricing">
                    <Button variant="outline" className="border-[rgba(45,226,230,0.3)] text-[#EAF0FF] hover:bg-[#121F36] rounded-[14px] px-6 py-6 text-base">
                      View All Plans
                    </Button>
                  </Link>
                </div>
              </div>

              <div className="grid grid-cols-2 gap-4">
                <div className="pl-card p-6">
                  <p className="text-sm text-[#9FB0D0] mb-2">Starter</p>
                  <p className="text-3xl font-bold text-[#EAF0FF] font-heading">Free</p>
                  <p className="text-xs text-[#9FB0D0] mt-1">5 sites, 1 user</p>
                </div>
                <div className="pl-card p-6 border-[rgba(45,226,230,0.3)]">
                  <p className="text-sm text-[#2DE2E6] mb-2">Pro</p>
                  <p className="text-3xl font-bold text-[#EAF0FF] font-heading">$49<span className="text-base font-normal text-[#9FB0D0]">/mo</span></p>
                  <p className="text-xs text-[#9FB0D0] mt-1">Unlimited, 5 users</p>
                </div>
              </div>
            </div>
          </div>
        </section>

        {/* Final CTA */}
        <section className="py-24 px-6">
          <div className="max-w-3xl mx-auto text-center">
            <h2 className="text-3xl md:text-5xl font-bold text-[#EAF0FF] font-heading mb-6 leading-tight">
              Stop guessing.<br />
              <span className="pulse-underline">Start diagnosing.</span>
            </h2>
            <p className="text-lg text-[#9FB0D0] mb-8 max-w-lg mx-auto">
              Your first audit is free. See exactly what's blocking your site from ranking—in under 5 minutes.
            </p>
            <Link href="/signup">
              <Button className="bg-[#2DE2E6] text-[#0B1220] hover:bg-[#2DE2E6]/90 font-semibold rounded-[14px] px-8 py-6 text-lg gap-2">
                Run Your Free Audit <ArrowRight className="w-5 h-5" />
              </Button>
            </Link>
          </div>
        </section>
      </main>
      <Footer />
    </>
  )
}
