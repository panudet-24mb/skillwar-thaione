import { Hero } from "@/components/home/Hero";
import { Assistant, Identity, Services } from "@/components/home/Interactive";
import { BuddyLink, Community, Faq, Final, Kiosk, Partners, PromiseSection, Story, WhoSection } from "@/components/home/Sections";

/** Home page ported from mockup/index.html; the ask box and every card open /chat?q= (FR7.1). */
export default function HomePage() {
  return (
    <>
      <Hero />
      <Story />
      <WhoSection />
      <Identity />
      <Assistant />
      <Kiosk />
      <Services />
      <Community />
      <Partners />
      <PromiseSection />
      <Faq />
      <Final />
      <BuddyLink />
    </>
  );
}
