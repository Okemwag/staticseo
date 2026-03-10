'use client'

import Link from 'next/link'
import { Button } from '@/components/ui/button'
import { useState } from 'react'
import { Menu, X } from 'lucide-react'

export default function Header() {
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false)

  return (
    <header className="fixed top-0 left-0 right-0 z-50 border-b border-[rgba(45,226,230,0.1)] bg-[#0B1220]/90 backdrop-blur-md">
      <div className="max-w-7xl mx-auto px-6">
        <div className="flex items-center justify-between h-16">
          {/* Logo */}
          <Link href="/" className="flex items-center gap-2">
            <div className="w-8 h-8 rounded-lg bg-gradient-to-br from-[#2DE2E6] to-[#2DE2E6]/60 flex items-center justify-center">
              <svg className="w-5 h-5 text-[#0B1220]" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5">
                <path d="M3 12h4l3-9 4 18 3-9h4" />
              </svg>
            </div>
            <span className="font-heading text-lg font-semibold text-[#EAF0FF]">
              Rank<span className="pulse-underline">Pulse</span>
            </span>
          </Link>

          {/* Desktop Nav */}
          <nav className="hidden md:flex items-center gap-8">
            <Link href="#features" className="text-sm text-[#9FB0D0] hover:text-[#EAF0FF] transition-colors">
              Features
            </Link>
            <Link href="#how-it-works" className="text-sm text-[#9FB0D0] hover:text-[#EAF0FF] transition-colors">
              How It Works
            </Link>
            <Link href="#pricing" className="text-sm text-[#9FB0D0] hover:text-[#EAF0FF] transition-colors">
              Pricing
            </Link>
            <Link href="/login" className="text-sm text-[#9FB0D0] hover:text-[#EAF0FF] transition-colors">
              Sign In
            </Link>
          </nav>

          {/* CTA */}
          <div className="hidden md:flex items-center gap-3">
            <Link href="/signup">
              <Button className="bg-[#2DE2E6] text-[#0B1220] hover:bg-[#2DE2E6]/90 font-medium rounded-[14px] px-5">
                Start Free Audit
              </Button>
            </Link>
          </div>

          {/* Mobile menu button */}
          <button
            onClick={() => setMobileMenuOpen(!mobileMenuOpen)}
            className="md:hidden p-2 text-[#9FB0D0]"
          >
            {mobileMenuOpen ? <X className="w-6 h-6" /> : <Menu className="w-6 h-6" />}
          </button>
        </div>

        {/* Mobile menu */}
        {mobileMenuOpen && (
          <div className="md:hidden py-4 border-t border-[rgba(45,226,230,0.1)]">
            <nav className="flex flex-col gap-4">
              <Link href="#features" className="text-sm text-[#9FB0D0] hover:text-[#EAF0FF]" onClick={() => setMobileMenuOpen(false)}>
                Features
              </Link>
              <Link href="#how-it-works" className="text-sm text-[#9FB0D0] hover:text-[#EAF0FF]" onClick={() => setMobileMenuOpen(false)}>
                How It Works
              </Link>
              <Link href="#pricing" className="text-sm text-[#9FB0D0] hover:text-[#EAF0FF]" onClick={() => setMobileMenuOpen(false)}>
                Pricing
              </Link>
              <Link href="/login" className="text-sm text-[#9FB0D0] hover:text-[#EAF0FF]" onClick={() => setMobileMenuOpen(false)}>
                Sign In
              </Link>
              <Link href="/signup" onClick={() => setMobileMenuOpen(false)}>
                <Button className="w-full bg-[#2DE2E6] text-[#0B1220] hover:bg-[#2DE2E6]/90 font-medium rounded-[14px]">
                  Start Free Audit
                </Button>
              </Link>
            </nav>
          </div>
        )}
      </div>
    </header>
  )
}
