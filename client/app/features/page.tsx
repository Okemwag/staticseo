'use client'

import Link from 'next/link'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import {
  BarChart3,
  TrendingUp,
  Zap,
  Shield,
  Users,
  Rocket,
  Sparkles,
  Lock,
  Clock,
  Globe,
  AlertCircle,
  Gauge,
} from 'lucide-react'
import Header from '@/components/header'
import Footer from '@/components/footer'

const features = [
  {
    icon: BarChart3,
    name: 'Comprehensive Audits',
    description: 'Get detailed SEO audits covering on-page, technical, and off-page factors with actionable recommendations.',
  },
  {
    icon: TrendingUp,
    name: 'Rank Tracking',
    description: 'Monitor keyword rankings across search engines in real-time and get alerts for significant changes.',
  },
  {
    icon: Zap,
    name: 'Competitor Analysis',
    description: 'Analyze competitor strategies, identify gaps, and stay ahead with competitive intelligence.',
  },
  {
    icon: Shield,
    name: 'Data Security',
    description: 'Enterprise-grade security with encrypted data storage and regular backups for peace of mind.',
  },
  {
    icon: Users,
    name: 'Team Collaboration',
    description: 'Work seamlessly with your team with role-based access control and real-time updates.',
  },
  {
    icon: Rocket,
    name: 'Custom Reports',
    description: 'Generate professional reports for clients with customizable branding and insights.',
  },
  {
    icon: Sparkles,
    name: 'AI-Powered Insights',
    description: 'Get intelligent recommendations powered by machine learning to optimize your SEO strategy.',
  },
  {
    icon: Lock,
    name: 'Backlink Analysis',
    description: 'Discover new backlink opportunities and monitor your link profile for quality and authority.',
  },
  {
    icon: Clock,
    name: 'Historical Data',
    description: 'Access 5+ years of historical data to identify trends and measure long-term progress.',
  },
  {
    icon: Globe,
    name: 'Multi-Language Support',
    description: 'Track keywords and analyze content in multiple languages and geographic regions.',
  },
  {
    icon: AlertCircle,
    name: 'Alerts & Notifications',
    description: 'Get instant notifications for ranking changes, technical issues, and competitive movements.',
  },
  {
    icon: Gauge,
    name: 'Performance Metrics',
    description: 'Comprehensive metrics including CTR, impressions, and conversion tracking integration.',
  },
]

export default function FeaturesPage() {
  return (
    <>
      <Header />
      <main className="min-h-screen bg-background">
        {/* Hero Section */}
        <section className="px-4 py-20 text-center">
          <div className="max-w-3xl mx-auto">
            <h1 className="text-4xl md:text-5xl font-bold text-foreground mb-6 text-balance">
              Powerful Features Built for SEO Success
            </h1>
            <p className="text-lg text-foreground/70 text-balance">
              Everything you need to dominate search results and grow your organic traffic.
            </p>
          </div>
        </section>

        {/* Features Grid */}
        <section className="px-4 py-12 max-w-6xl mx-auto">
          <div className="grid md:grid-cols-2 lg:grid-cols-3 gap-6">
            {features.map((feature) => {
              const Icon = feature.icon
              return (
                <Card key={feature.name} className="p-6 hover:shadow-lg transition-shadow">
                  <Icon className="w-12 h-12 text-primary mb-4" />
                  <h3 className="text-xl font-semibold text-foreground mb-3">{feature.name}</h3>
                  <p className="text-foreground/70">{feature.description}</p>
                </Card>
              )
            })}
          </div>
        </section>

        {/* Detailed Features Sections */}
        <section className="px-4 py-20 bg-secondary/20">
          <div className="max-w-6xl mx-auto">
            <h2 className="text-3xl font-bold text-foreground mb-12 text-center text-balance">
              Deep Dive Into Our Features
            </h2>

            {/* Feature 1 */}
            <div className="mb-16 grid md:grid-cols-2 gap-8 items-center">
              <div>
                <h3 className="text-2xl font-bold text-foreground mb-4">Complete SEO Audits</h3>
                <p className="text-foreground/70 mb-6 leading-relaxed">
                  Our comprehensive audit engine scans your entire website to identify SEO issues. Get detailed reports on technical SEO, on-page optimization, content quality, and more.
                </p>
                <ul className="space-y-3">
                  {['Technical SEO analysis', 'On-page optimization checks', 'Content quality scoring', 'Schema markup validation'].map((item) => (
                    <li key={item} className="flex gap-3 items-center text-foreground/80">
                      <span className="w-2 h-2 bg-primary rounded-full" />
                      {item}
                    </li>
                  ))}
                </ul>
              </div>
              <Card className="p-8 bg-card">
                <div className="space-y-4">
                  {['Issues Found', '847', 'Critical', '12', 'Warnings', '134'].map((item, i) => (
                    i % 2 === 0 ? (
                      <div key={item} className="flex justify-between items-center pb-4 border-b">
                        <span className="text-foreground/70 text-sm">{item}</span>
                        <span className="text-2xl font-bold text-foreground">{[847, 12, 134][i / 2]}</span>
                      </div>
                    ) : null
                  ))}
                </div>
              </Card>
            </div>

            {/* Feature 2 */}
            <div className="mb-16 grid md:grid-cols-2 gap-8 items-center md:flex-row-reverse">
              <div className="order-2 md:order-1">
                <Card className="p-8 bg-card">
                  <div className="space-y-4">
                    {[
                      { label: 'Keyword 1', value: '#5' },
                      { label: 'Keyword 2', value: '#8' },
                      { label: 'Keyword 3', value: '#2' },
                    ].map((item) => (
                      <div key={item.label} className="flex justify-between items-center pb-4 border-b">
                        <span className="text-foreground/70">{item.label}</span>
                        <span className="font-bold text-primary">{item.value}</span>
                      </div>
                    ))}
                  </div>
                </Card>
              </div>
              <div className="order-1 md:order-2">
                <h3 className="text-2xl font-bold text-foreground mb-4">Real-Time Rank Tracking</h3>
                <p className="text-foreground/70 mb-6 leading-relaxed">
                  Track keyword rankings across all major search engines. Get real-time updates and historical data to monitor progress over time.
                </p>
                <ul className="space-y-3">
                  {['Real-time updates', 'Multi-engine tracking', 'Position change alerts', 'Historical graphs'].map((item) => (
                    <li key={item} className="flex gap-3 items-center text-foreground/80">
                      <span className="w-2 h-2 bg-primary rounded-full" />
                      {item}
                    </li>
                  ))}
                </ul>
              </div>
            </div>

            {/* Feature 3 */}
            <div className="grid md:grid-cols-2 gap-8 items-center">
              <div>
                <h3 className="text-2xl font-bold text-foreground mb-4">Competitive Intelligence</h3>
                <p className="text-foreground/70 mb-6 leading-relaxed">
                  Understand your competitors' strategies and find opportunities to outrank them. Monitor their keywords, backlinks, and content.
                </p>
                <ul className="space-y-3">
                  {['Competitor tracking', 'Keyword gap analysis', 'Backlink intelligence', 'Content benchmarking'].map((item) => (
                    <li key={item} className="flex gap-3 items-center text-foreground/80">
                      <span className="w-2 h-2 bg-primary rounded-full" />
                      {item}
                    </li>
                  ))}
                </ul>
              </div>
              <Card className="p-8 bg-card">
                <h4 className="font-semibold text-foreground mb-4">Competitor Comparison</h4>
                <div className="space-y-4">
                  {[
                    { name: 'You', value: '45%' },
                    { name: 'Competitor A', value: '32%' },
                    { name: 'Competitor B', value: '23%' },
                  ].map((item) => (
                    <div key={item.name}>
                      <div className="flex justify-between items-center mb-2">
                        <span className="text-sm text-foreground/70">{item.name}</span>
                        <span className="font-semibold text-foreground">{item.value}</span>
                      </div>
                      <div className="w-full bg-muted rounded-full h-2">
                        <div
                          className="bg-primary h-2 rounded-full"
                          style={{ width: item.value }}
                        />
                      </div>
                    </div>
                  ))}
                </div>
              </Card>
            </div>
          </div>
        </section>

        {/* CTA Section */}
        <section className="px-4 py-20">
          <div className="max-w-3xl mx-auto text-center">
            <h2 className="text-3xl font-bold text-foreground mb-6">
              Experience All Features Risk-Free
            </h2>
            <p className="text-lg text-foreground/70 mb-8">
              Start your 14-day free trial today and see why thousands of SEO professionals trust RankPulse.
            </p>
            <Link href="/signup">
              <Button size="lg">Start Free Trial</Button>
            </Link>
          </div>
        </section>
      </main>
      <Footer />
    </>
  )
}
