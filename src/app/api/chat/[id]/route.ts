import { route } from "@/api/runtime";
import { R } from "@/api/routes";

export const GET = route(R.getThread);
export const POST = route(R.sendChat);
