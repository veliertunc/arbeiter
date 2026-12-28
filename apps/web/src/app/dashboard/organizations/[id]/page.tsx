import { OrganizationDetail } from "../../../../components/dashboard/OrganizationDetail";

export default async function Page({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  return <OrganizationDetail id={id} />;
}
