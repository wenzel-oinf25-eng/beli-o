import type { Metadata } from "next";
import { Suspense } from "react";
import { getT } from "@/lib/i18n-server";
import { requireRole } from "@/lib/viewer";
import { ChatView } from "./view";
export async function generateMetadata(): Promise<Metadata> { return { title: (await getT())("Chat") }; }
export default async function Page() {
  await requireRole(["BUYER", "SELLER"], "/chat");
  return <Suspense><ChatView /></Suspense>;
}
