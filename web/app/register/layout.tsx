import { DemoOnlyRedirect } from "@/components/Demo";

export default function RegisterLayout({ children }: Readonly<{ children: React.ReactNode }>) {
  return <DemoOnlyRedirect>{children}</DemoOnlyRedirect>;
}
