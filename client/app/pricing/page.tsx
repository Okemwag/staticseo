'use client'

import Link from 'next/link'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Check } from 'lucide-react'
import Header from '@/components/header'
import Footer from '@/components/footer'

const plans = [
  {
    name: 'Starter',
    price: '$29',
    period: '/month',
    description: 'Perfect for freelancers and small businesses',
    features: [
      'Up to 5 projects',
      '500 keyword tracking',
      'Monthly reports',
      'Email support',
      'Basic competitor analysis',
      'API access',
    ],
    popular: false,
  },
  {
    name: 'Professional',
    price: '$99',
    period: '/month',
    description: 'Ideal for agencies and growing teams',
    features: [
      'Unlimited projects',
      '5,000+ keyword tracking',
      'Weekly reports',
      'Priority email support',
      'Advanced competitor analysis',
      'API access',
      'Team collaboration',
      'Custom branding',
      'Rank tracking updates',
    ],
    popular: true,
  },
  {
    name: 'Enterprise',
    price: 'Custom',
    period: 'pricing',
    description: 'For large organizations with unique needs',
    features: [
      'Unlimited everything',
      'Dedicated account manager',
      '24/7 phone support',
      'Custom integrations',
      'Advanced reporting',
      'White-label solution',
      'API priority support',
      'Training and onboarding',
      'SLA guarantee',
    ],
    popular: false,
  },
]

export default function PricingPage() {
  return (
    <>
      <Header />
      <main className="min-h-screen bg-background">
        {/* Hero Section */}
        <section className="px-4 py-20 text-center">
          <div className="max-w-3xl mx-auto">
            <h1 className="text-4xl md:text-5xl font-bold text-foreground mb-6 text-balance">
              Simple, Transparent Pricing
            </h1>
            <p className="text-lg text-foreground/70 mb-8 text-balance">
              Choose the perfect plan for your SEO needs. All plans include a 14-day free trial.
            </p>
          </div>
        </section>

        {/* Pricing Cards */}
        <section className="px-4 py-12 max-w-6xl mx-auto">
          <div className="grid md:grid-cols-3 gap-8">
            {plans.map((plan) => (
              <Card
                key={plan.name}
                className={`p-8 relative transition-all ${
                  plan.popular ? 'ring-2 ring-primary scale-105 md:scale-110' : ''
                }`}
              >
                {plan.popular && (
                  <div className="absolute -top-4 left-1/2 -translate-x-1/2">
                    <span className="bg-primary text-primary-foreground px-4 py-1 rounded-full text-sm font-semibold">
                      Most Popular
                    </span>
                  </div>
                )}

                <div className="mb-8">
                  <h2 className="text-2xl font-bold text-foreground mb-2">{plan.name}</h2>
                  <p className="text-foreground/70 text-sm mb-4">{plan.description}</p>
                  <div className="mb-4">
                    <span className="text-5xl font-bold text-foreground">{plan.price}</span>
                    <span className="text-foreground/70 text-sm ml-2">{plan.period}</span>
                  </div>
                </div>

                <Link href="/signup" className="w-full block mb-8">
                  <Button
                    size="lg"
                    className="w-full"
                    variant={plan.popular ? 'default' : 'outline'}
                  >
                    Start Free Trial
                  </Button>
                </Link>

                <div className="space-y-4">
                  {plan.features.map((feature) => (
                    <div key={feature} className="flex gap-3 items-start">
                      <Check className="w-5 h-5 text-primary flex-shrink-0 mt-0.5" />
                      <span className="text-foreground/80">{feature}</span>
                    </div>
                  ))}
                </div>
              </Card>
            ))}
          </div>
        </section>

        {/* FAQ Section */}
        <section className="px-4 py-20 bg-secondary/20">
          <div className="max-w-3xl mx-auto">
            <h2 className="text-3xl font-bold text-center text-foreground mb-12 text-balance">
              Frequently Asked Questions
            </h2>

            <div className="space-y-6">
              {[
                {
                  q: 'Can I change plans anytime?',
                  a: 'Yes, you can upgrade or downgrade your plan at any time. Changes take effect immediately.',
                },
                {
                  q: 'Do you offer a money-back guarantee?',
                  a: 'Absolutely! We offer a 30-day money-back guarantee if you\'re not satisfied.',
                },
                {
                  q: 'What payment methods do you accept?',
                  a: 'We accept all major credit cards, PayPal, and bank transfers for enterprise plans.',
                },
                {
                  q: 'Is there a setup fee?',
                  a: 'No setup fees. You only pay your monthly subscription.',
                },
              ].map((item, i) => (
                <div key={i} className="bg-card p-6 rounded-lg">
                  <h3 className="font-semibold text-foreground mb-2">{item.q}</h3>
                  <p className="text-foreground/70">{item.a}</p>
                </div>
              ))}
            </div>
          </div>
        </section>

        {/* CTA Section */}
        <section className="px-4 py-20">
          <div className="max-w-3xl mx-auto text-center">
            <h2 className="text-3xl font-bold text-foreground mb-6">
              Ready to Grow Your SEO?
            </h2>
            <p className="text-lg text-foreground/70 mb-8">
              Start your free 14-day trial today. No credit card required.
            </p>
            <Link href="/signup">
              <Button size="lg">Get Started Now</Button>
            </Link>
          </div>
        </section>
      </main>
      <Footer />
    </>
  )
}
