import { getAuthState } from "@/lib/api/auth";

const primaryAction =
  "flex min-h-12 w-full items-center justify-center rounded-lg bg-accent px-5 font-semibold text-on-accent hover:bg-accent-hover focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-accent";

const secondaryAction =
  "flex min-h-12 w-full items-center justify-center rounded-lg border border-edge px-5 font-semibold text-foreground hover:bg-surface-hover focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-accent";

export async function AuthActions() {
  const auth = await getAuthState();

  if (auth.status === "unavailable") {
    return <p role="alert" className="text-muted">Сервис входа недоступен. Обновите страницу чуть позже.</p>;
  }

  if (auth.status === "authenticated") {
    return (
      <>
        <p className="mb-6 text-muted">Вы вошли в Silabus.</p>
        <form action={auth.links.logout} method="post">
          <button className={secondaryAction} type="submit">Выйти</button>
        </form>
      </>
    );
  }

  if (auth.links.register === null) {
    return (
      <>
        <p className="mb-6 text-muted">Войдите в Silabus с учётной записью ASPC.</p>
        <a className={primaryAction} href={auth.links.login}>Войти</a>
      </>
    );
  }

  return (
    <>
      <p className="mb-6 text-muted">Войдите или создайте аккаунт, чтобы начать.</p>
      <div className="grid gap-3">
        <a className={primaryAction} href={auth.links.register}>Создать аккаунт</a>
        <a className={secondaryAction} href={auth.links.login}>Войти</a>
      </div>
    </>
  );
}
