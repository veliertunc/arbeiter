export function Navigation() {
  return <nav className="nav">
    <a className="brand" href="#"><span>a</span> arbeiter</a>
    <div className="nav-links"><a href="#platform">Platform</a><a href="http://localhost:4322">Docs</a><a href="http://localhost:4321">Journal</a></div>
    <a className="nav-button" href="/dashboard">Open dashboard <span>↗</span></a>
  </nav>;
}
