import { OAuthCallback } from "../../../../components/auth/OAuthCallback";

export default async function Page({ searchParams }: { searchParams: Promise<{ code?: string | string[]; error?: string | string[] }> }) {
  const { code, error } = await searchParams;
  return <OAuthCallback code={typeof code === "string" ? code : ""} error={typeof error === "string" ? error : ""} />;
}
