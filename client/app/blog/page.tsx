'use client'

import Link from 'next/link'
import { Card } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Button } from '@/components/ui/button'
import { Calendar, User, ArrowRight } from 'lucide-react'
import Header from '@/components/header'
import Footer from '@/components/footer'
import { useState } from 'react'

const blogPosts = [
  {
    id: 1,
    title: '10 SEO Trends That Will Dominate in 2024',
    excerpt: 'Discover the latest SEO trends and strategies that will shape the digital marketing landscape in 2024. From AI integration to core web vitals optimization.',
    author: 'Sarah Chen',
    date: 'Jan 15, 2024',
    category: 'SEO Trends',
    slug: 'seo-trends-2024',
    readTime: '8 min read',
    image: 'https://images.unsplash.com/photo-1460925895917-aeb19be489c7?w=600&h=400&fit=crop',
  },
  {
    id: 2,
    title: 'How to Conduct a Technical SEO Audit',
    excerpt: 'A comprehensive guide to performing technical SEO audits. Learn how to identify and fix technical issues that affect your search rankings.',
    author: 'John Martinez',
    date: 'Jan 12, 2024',
    category: 'Technical SEO',
    slug: 'technical-seo-audit-guide',
    readTime: '12 min read',
    image: 'https://images.unsplash.com/photo-1516321318423-f06f70d504d0?w=600&h=400&fit=crop',
  },
  {
    id: 3,
    title: 'Keyword Research: The Complete 2024 Guide',
    excerpt: 'Master keyword research with our complete guide. Find high-value keywords that will drive qualified traffic to your website.',
    author: 'Emily Johnson',
    date: 'Jan 10, 2024',
    category: 'Keyword Research',
    slug: 'keyword-research-guide-2024',
    readTime: '10 min read',
    image: 'https://images.unsplash.com/photo-1552664730-d307ca884978?w=600&h=400&fit=crop',
  },
  {
    id: 4,
    title: 'Link Building Strategies That Actually Work',
    excerpt: 'Learn proven link building strategies used by top agencies. Build high-quality backlinks that boost your domain authority.',
    author: 'Michael Torres',
    date: 'Jan 8, 2024',
    category: 'Link Building',
    slug: 'link-building-strategies',
    readTime: '9 min read',
    image: 'https://images.unsplash.com/photo-1557821552-17105176677c?w=600&h=400&fit=crop',
  },
  {
    id: 5,
    title: 'Content Optimization for Better Rankings',
    excerpt: 'Discover how to optimize your content for search engines and users. Increase relevance and improve your click-through rates.',
    author: 'Lisa Wang',
    date: 'Jan 5, 2024',
    category: 'Content Strategy',
    slug: 'content-optimization-guide',
    readTime: '11 min read',
    image: 'https://images.unsplash.com/photo-1504384308090-c894fdcc538d?w=600&h=400&fit=crop',
  },
  {
    id: 6,
    title: 'RankPulse Success: Case Studies',
    excerpt: 'Read how leading agencies and freelancers use RankPulse to achieve exceptional SEO results for their clients.',
    author: 'David Kim',
    date: 'Jan 1, 2024',
    category: 'Case Studies',
    slug: 'rankpulse-success-cases',
    readTime: '7 min read',
    image: 'https://images.unsplash.com/photo-1551288049-bebda4e38f71?w=600&h=400&fit=crop',
  },
]

export default function BlogPage() {
  const [searchTerm, setSearchTerm] = useState('')

  const filteredPosts = blogPosts.filter(
    (post) =>
      post.title.toLowerCase().includes(searchTerm.toLowerCase()) ||
      post.excerpt.toLowerCase().includes(searchTerm.toLowerCase()) ||
      post.category.toLowerCase().includes(searchTerm.toLowerCase())
  )

  return (
    <>
      <Header />
      <main className="min-h-screen bg-background">
        {/* Hero Section */}
        <section className="px-4 py-20 text-center bg-secondary/20">
          <div className="max-w-3xl mx-auto">
            <h1 className="text-4xl md:text-5xl font-bold text-foreground mb-6 text-balance">
              SEO Knowledge Base
            </h1>
            <p className="text-lg text-foreground/70 mb-8 text-balance">
              Expert tips, strategies, and insights to help you master SEO and grow your organic traffic.
            </p>
          </div>
        </section>

        {/* Search Section */}
        <section className="px-4 py-12 max-w-6xl mx-auto">
          <div className="relative mb-12">
            <Input
              type="search"
              placeholder="Search articles..."
              value={searchTerm}
              onChange={(e) => setSearchTerm(e.target.value)}
              className="w-full"
            />
          </div>

          {filteredPosts.length === 0 ? (
            <div className="text-center py-12">
              <p className="text-foreground/70 text-lg">No articles found matching your search.</p>
            </div>
          ) : (
            <>
              {/* Featured Post */}
              {filteredPosts.length > 0 && (
                <div className="mb-12">
                  <Card className="overflow-hidden hover:shadow-lg transition-shadow">
                    <div className="grid md:grid-cols-2 gap-8 p-8">
                      <div className="relative overflow-hidden rounded-lg">
                        <img
                          src={filteredPosts[0].image || "/placeholder.svg"}
                          alt={filteredPosts[0].title}
                          className="w-full h-64 md:h-full object-cover hover:scale-105 transition-transform duration-300"
                        />
                      </div>
                      <div className="flex flex-col justify-between">
                        <div>
                          <span className="text-sm font-semibold text-primary bg-primary/10 px-3 py-1 rounded-full">
                            {filteredPosts[0].category}
                          </span>
                          <h2 className="text-3xl font-bold text-foreground mt-4 mb-3 text-balance">
                            {filteredPosts[0].title}
                          </h2>
                          <p className="text-foreground/70 text-lg leading-relaxed mb-6">
                            {filteredPosts[0].excerpt}
                          </p>
                        </div>
                        <div className="flex items-center justify-between pt-6 border-t">
                          <div className="flex items-center gap-4 text-sm text-foreground/60">
                            <div className="flex items-center gap-1">
                              <User className="w-4 h-4" />
                              {filteredPosts[0].author}
                            </div>
                            <div className="flex items-center gap-1">
                              <Calendar className="w-4 h-4" />
                              {filteredPosts[0].date}
                            </div>
                          </div>
                          <Link href={`/blog/${filteredPosts[0].slug}`}>
                            <Button variant="ghost" size="sm" className="gap-2">
                              Read <ArrowRight className="w-4 h-4" />
                            </Button>
                          </Link>
                        </div>
                      </div>
                    </div>
                  </Card>
                </div>
              )}

              {/* Blog Grid */}
              <div className="grid md:grid-cols-2 lg:grid-cols-3 gap-6">
                {filteredPosts.slice(1).map((post) => (
                  <Link key={post.id} href={`/blog/${post.slug}`}>
                    <Card className="overflow-hidden hover:shadow-lg transition-all h-full flex flex-col cursor-pointer group">
                      <div className="relative overflow-hidden h-48">
                        <img
                          src={post.image || "/placeholder.svg"}
                          alt={post.title}
                          className="w-full h-full object-cover group-hover:scale-105 transition-transform duration-300"
                        />
                      </div>
                      <div className="p-6 flex-1 flex flex-col">
                        <span className="text-xs font-semibold text-primary bg-primary/10 px-2 py-1 rounded-full w-fit mb-3">
                          {post.category}
                        </span>
                        <h3 className="text-lg font-semibold text-foreground mb-2 text-balance line-clamp-2 group-hover:text-primary transition-colors">
                          {post.title}
                        </h3>
                        <p className="text-foreground/70 text-sm mb-4 line-clamp-2 flex-1">
                          {post.excerpt}
                        </p>
                        <div className="flex items-center justify-between pt-4 border-t text-xs text-foreground/60">
                          <span>{post.readTime}</span>
                          <span>{post.date}</span>
                        </div>
                      </div>
                    </Card>
                  </Link>
                ))}
              </div>
            </>
          )}
        </section>

        {/* Newsletter CTA */}
        <section className="px-4 py-20 bg-primary/10">
          <div className="max-w-2xl mx-auto text-center">
            <h2 className="text-3xl font-bold text-foreground mb-4">Stay Updated</h2>
            <p className="text-foreground/70 mb-8">
              Get the latest SEO tips and strategies delivered to your inbox.
            </p>
            <div className="flex gap-3 max-w-md mx-auto">
              <Input type="email" placeholder="your@email.com" />
              <Button>Subscribe</Button>
            </div>
          </div>
        </section>
      </main>
      <Footer />
    </>
  )
}
