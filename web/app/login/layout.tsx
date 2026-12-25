import { DemoOnlyRedirect } from "@/components/Demo";

export default function LoginLayout({ children }: Readonly<{ children: React.ReactNode }>) {
  return <DemoOnlyRedirect>{children}</DemoOnlyRedirect>;
}
