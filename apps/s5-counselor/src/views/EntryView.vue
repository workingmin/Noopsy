<template>
  <div class="entry">
    <header class="entry-head">
      <span class="eyebrow">NOOPSY · S5 COUNSELING</span>
      <h1>咨询服务端</h1>
      <p>
        咨询师 App 与入驻机构 Web 工作台共用服务域。派单、排班、个案记录与履约质控均为合成演示数据。
      </p>
    </header>

    <div class="entry-grid">
      <RouterLink class="entry-card app" to="/app">
        <span class="entry-tag">移动端 · /counselor/app</span>
        <h2>咨询师 App</h2>
        <p>今日日程、入会入口、个案与结构化咨询记录；记录仅本人与督导可见。</p>
        <span class="entry-enter">进入 App →</span>
      </RouterLink>
      <RouterLink class="entry-card web" to="/web">
        <span class="entry-tag">桌面端 · /counselor/web</span>
        <h2>机构 Web 工作台</h2>
        <p>派单与排班、咨询师管理、履约质控与对账口径；面向机构管理员。</p>
        <span class="entry-enter">进入 Web →</span>
      </RouterLink>
    </div>

    <footer class="entry-foot">
      <span>演示环境 · 合成数据 · 非诊断用途</span>
      <a href="/">返回演示入口</a>
    </footer>
  </div>
</template>
