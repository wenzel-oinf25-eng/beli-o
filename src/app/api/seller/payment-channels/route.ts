import { route } from "@/api/runtime";
import { R } from "@/api/routes";

export const GET = route(R.myPaymentChannels);
export const PUT = route(R.savePaymentChannels);
