'use client'

import Link from 'next/link'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Calendar, User, ArrowLeft, Share2 } from 'lucide-react'
import Header from '@/components/header'
import Footer from '@/components/footer'
import { useParams } from 'next/navigation'

const blogPostsMap: Record<string, any> = {
  'seo-trends-2024': {
    title: '10 SEO Trends That Will Dominate in 2024',
    author: 'Sarah Chen',
    date: 'Jan 15, 2024',
    category: 'SEO Trends',
    readTime: '8 min read',
    image: 'https://images.unsplash.com/photo-1460925895917-aeb19be489c7?w=1200&h=600&fit=crop',
    content: `
      <h2>Introduction</h2>
      <p>The SEO landscape is constantly evolving, and staying ahead of the curve is essential for digital success. In this comprehensive guide, we'll explore the 10 most important SEO trends that will shape the industry in 2024.</p>

      <h2>1. AI-Powered Search Results</h2>
      <p>Artificial intelligence continues to play a larger role in how search engines rank and display results. Google's AI integration, particularly with tools like Generative AI, is changing how content appears in search results. To adapt, focus on creating high-quality, authoritative content that answers user questions comprehensively.</p>

      <h2>2. Core Web Vitals Optimization</h2>
      <p>Page experience signals, including Core Web Vitals, remain crucial ranking factors. Ensure your website loads quickly, is visually stable, and is interactive. Focus on improving your Largest Contentful Paint (LCP), First Input Delay (FID), and Cumulative Layout Shift (CLS) scores.</p>

      <h2>3. Voice Search Optimization</h2>
      <p>With the rise of smart speakers and voice assistants, optimizing for voice search is more important than ever. Voice searches tend to be more conversational and longer than typed queries. Focus on natural language and long-tail keywords in your content strategy.</p>

      <h2>4. E-E-A-T Emphasis</h2>
      <p>Google's focus on Experience, Expertise, Authoritativeness, and Trustworthiness continues to grow. Build your E-E-A-T signals by creating authoritative content, building backlinks from credible sources, and establishing your brand as an industry expert.</p>

      <h2>5. Mobile-First Indexing</h2>
      <p>Google now predominantly uses mobile versions of websites for indexing and ranking. Ensure your mobile experience is excellent and your website is fully responsive across all devices.</p>

      <h2>Conclusion</h2>
      <p>Staying updated with SEO trends is essential for maintaining and improving your search rankings. By focusing on these key areas in 2024, you'll be well-positioned to succeed in organic search.</p>
    `,
  },
  'technical-seo-audit-guide': {
    title: 'How to Conduct a Technical SEO Audit',
    author: 'John Martinez',
    date: 'Jan 12, 2024',
    category: 'Technical SEO',
    readTime: '12 min read',
    image: 'https://images.unsplash.com/photo-1516321318423-f06f70d504d0?w=1200&h=600&fit=crop',
    content: `
      <h2>What is a Technical SEO Audit?</h2>
      <p>A technical SEO audit is a comprehensive analysis of your website's technical foundation. It identifies issues that might prevent search engines from crawling and indexing your site effectively.</p>

      <h2>1. Check Your Site's Crawlability</h2>
      <p>Start by checking if search engines can crawl your website. Use Google Search Console to see if there are any crawl errors. Your robots.txt file should allow search engines to crawl important pages.</p>

      <h2>2. Analyze Your Site Structure</h2>
      <p>A clear, logical site structure helps search engines understand your content hierarchy. Ensure you have a proper URL structure that reflects your content organization.</p>

      <h2>3. Review Your Internal Linking</h2>
      <p>Internal links help search engines discover pages on your site and establish information hierarchy. Use descriptive anchor text and ensure important pages have adequate internal links.</p>

      <h2>4. Check for Duplicate Content</h2>
      <p>Duplicate content can confuse search engines and dilute your link equity. Use canonical tags to indicate your preferred versions of pages and implement proper redirects.</p>

      <h2>5. Optimize Your Page Speed</h2>
      <p>Page speed is a ranking factor and affects user experience. Use Google PageSpeed Insights to identify speed issues and implement optimizations like image compression and caching.</p>

      <h2>Conclusion</h2>
      <p>A thorough technical SEO audit is the foundation of any successful SEO strategy. Regularly performing these checks will ensure your website remains optimized for search engines.</p>
    `,
  },
  'keyword-research-guide-2024': {
    title: 'Keyword Research: The Complete 2024 Guide',
    author: 'Emily Johnson',
    date: 'Jan 10, 2024',
    category: 'Keyword Research',
    readTime: '10 min read',
    image: 'https://images.unsplash.com/photo-1552664730-d307ca884978?w=1200&h=600&fit=crop',
    content: `
      <h2>Why Keyword Research Matters</h2>
      <p>Keyword research is the foundation of successful SEO. It helps you understand what your audience is searching for and how to reach them through organic search.</p>

      <h2>1. Understand Your Audience</h2>
      <p>Before you start researching keywords, develop a deep understanding of your target audience. What problems are they trying to solve? What information are they seeking?</p>

      <h2>2. Identify Seed Keywords</h2>
      <p>Start with broad, general keywords related to your business or industry. These seed keywords will form the basis for your more detailed research.</p>

      <h2>3. Analyze Keyword Metrics</h2>
      <p>Look at search volume, keyword difficulty, and intent. Focus on keywords with decent search volume but lower difficulty to find quick wins.</p>

      <h2>4. Evaluate Keyword Intent</h2>
      <p>Keywords fall into four intent categories: informational, navigational, commercial, and transactional. Match your content to the intent of your target keywords.</p>

      <h2>5. Competitive Analysis</h2>
      <p>Analyze your competitors' keywords to identify opportunities and gaps. Look for keywords they rank for that you don't.</p>

      <h2>Conclusion</h2>
      <p>Thorough keyword research is essential for building a successful SEO strategy. Invest time in this phase to ensure your efforts target the right audience.</p>
    `,
  },
}

export default function BlogPostPage() {
  const params = useParams()
  const slug = params.slug as string
  const post = blogPostsMap[slug]

  if (!post) {
    return (
      <>
        <Header />
        <main className="min-h-screen bg-background flex items-center justify-center">
          <div className="text-center">
            <h1 className="text-2xl font-bold text-foreground mb-4">Post Not Found</h1>
            <Link href="/blog">
              <Button>Back to Blog</Button>
            </Link>
          </div>
        </main>
        <Footer />
      </>
    )
  }

  return (
    <>
      <Header />
      <main className="min-h-screen bg-background">
        {/* Hero Section */}
        <section className="w-full">
          <img
            src={post.image || "/placeholder.svg"}
            alt={post.title}
            className="w-full h-96 object-cover"
          />
        </section>

        {/* Article Content */}
        <section className="px-4 py-12 max-w-3xl mx-auto">
          <Link href="/blog" className="flex items-center gap-2 text-primary hover:underline mb-8">
            <ArrowLeft className="w-4 h-4" /> Back to Blog
          </Link>

          <article>
            {/* Header */}
            <div className="mb-8">
              <span className="text-sm font-semibold text-primary bg-primary/10 px-3 py-1 rounded-full">
                {post.category}
              </span>
              <h1 className="text-4xl md:text-5xl font-bold text-foreground my-6 text-balance">
                {post.title}
              </h1>

              <div className="flex flex-wrap gap-4 text-foreground/70 border-b pb-6">
                <div className="flex items-center gap-2">
                  <User className="w-4 h-4" />
                  {post.author}
                </div>
                <div className="flex items-center gap-2">
                  <Calendar className="w-4 h-4" />
                  {post.date}
                </div>
                <span>{post.readTime}</span>
              </div>
            </div>

            {/* Content */}
            <div
              className="prose prose-lg dark:prose-invert max-w-none mb-12"
              style={{ '--tw-prose-body': 'var(--foreground)' } as any}
            >
              <style>{`
                .prose h2 {
                  @apply text-2xl font-bold text-foreground mt-8 mb-4;
                }
                .prose p {
                  @apply text-foreground/80 leading-relaxed mb-4;
                }
              `}</style>
              <div
                dangerouslySetInnerHTML={{ __html: post.content }}
                className="space-y-4"
              />
            </div>

            {/* Share Section */}
            <Card className="p-6 bg-secondary/20 border-none">
              <div className="flex items-center gap-4">
                <Share2 className="w-5 h-5 text-foreground/70" />
                <span className="text-foreground/70">Share this article</span>
                <div className="flex gap-3 ml-auto">
                  <Button size="sm" variant="outline">Twitter</Button>
                  <Button size="sm" variant="outline">LinkedIn</Button>
                  <Button size="sm" variant="outline">Copy Link</Button>
                </div>
              </div>
            </Card>

            {/* Author Bio */}
            <Card className="p-6 mt-12">
              <div className="flex items-start gap-4">
                <div className="w-16 h-16 bg-primary/10 rounded-full flex items-center justify-center flex-shrink-0">
                  <User className="w-8 h-8 text-primary" />
                </div>
                <div className="flex-1">
                  <h3 className="font-semibold text-foreground mb-1">{post.author}</h3>
                  <p className="text-foreground/70 text-sm">
                    {post.author} is an SEO expert with over 10 years of experience helping businesses achieve their digital marketing goals.
                  </p>
                </div>
              </div>
            </Card>
          </article>

          {/* Related Articles */}
          <section className="mt-16">
            <h2 className="text-2xl font-bold text-foreground mb-8">Related Articles</h2>
            <div className="grid md:grid-cols-2 gap-6">
              {[
                {
                  title: 'The Complete Guide to Core Web Vitals',
                  slug: 'seo-trends-2024',
                },
                {
                  title: 'Backlink Analysis for Better Rankings',
                  slug: 'link-building-strategies',
                },
              ].map((article) => (
                <Link key={article.slug} href={`/blog/${article.slug}`}>
                  <Card className="p-6 hover:shadow-lg transition-shadow cursor-pointer h-full">
                    <h3 className="font-semibold text-foreground hover:text-primary transition-colors mb-2">
                      {article.title}
                    </h3>
                    <Button variant="ghost" size="sm" className="gap-2">
                      Read More <ArrowLeft className="w-4 h-4 rotate-180" />
                    </Button>
                  </Card>
                </Link>
              ))}
            </div>
          </section>
        </section>
      </main>
      <Footer />
    </>
  )
}
