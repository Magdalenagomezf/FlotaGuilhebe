import { Link } from "react-router";
import { PageHeader } from "../components/layout/PageHeader";

export default function NoEncontrada() {
  return (
    <>
      <PageHeader title="No encontramos esta página" subtitle="Puede que el enlace esté mal escrito." />
      <Link
        to="/"
        className="inline-flex min-h-12 items-center rounded-full bg-brand-600 px-6 font-semibold text-white hover:bg-brand-700"
      >
        Volver al inicio
      </Link>
    </>
  );
}
