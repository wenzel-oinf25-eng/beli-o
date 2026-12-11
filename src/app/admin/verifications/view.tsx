"use client";
import { AdminDashboard } from "../view";

/** Alamat lama /admin/verifications dipertahankan, langsung membuka tab verifikasi di dashboard admin. */
export function ModerationView() { return <AdminDashboard initialTab="verifications" />; }
