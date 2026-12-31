import { connection } from "next/server";

export async function GET() {
  await connection();
  const url = process.env.NEXT_PUBLIC_SUPABASE_URL;
  const key = process.env.NEXT_PUBLIC_SUPABASE_PUBLISHABLE_KEY;
  if (!url || !key) {
    return Response.json({ error: "Supabase configuration is missing" }, { status: 503 });
  }

  try {
    const response = await fetch(
      `${url}/rest/v1/crake_smoke?select=message&id=eq.1`,
      {
        headers: { apikey: key },
        cache: "no-store",
        redirect: "error",
        signal: AbortSignal.timeout(5000),
      },
    );
    if (response.ok) {
      const rows = await response.json();
      if (Array.isArray(rows) && rows.length === 1 && rows[0]?.message === "crake-ready") {
        return Response.json({ message: rows[0].message });
      }
    }
  } catch {
    // Return a generic error for network failures and invalid responses.
  }
  return Response.json({ error: "Supabase smoke fixture unavailable" }, { status: 503 });
}
