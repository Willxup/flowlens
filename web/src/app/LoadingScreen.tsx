export function LoadingScreen() {
  return (
    <main className="loading-screen" aria-busy="true">
      <section className="loading-card" role="status" aria-live="polite">
        <img
          className="loading-brand"
          src={`${import.meta.env.BASE_URL}favicon.svg`}
          width="48"
          height="48"
          alt=""
          aria-hidden="true"
        />
        <h1>FlowLens</h1>
        <p>正在加载流量观测界面…</p>
        <div className="loading-track" aria-hidden="true">
          <span />
        </div>
      </section>
    </main>
  );
}
