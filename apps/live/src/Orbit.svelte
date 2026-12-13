<svg class="orbit" viewBox="0 0 460 400" aria-hidden="true">
  <defs>
    <radialGradient id="sphere" cx=".29" cy=".18" r=".83">
      <stop stop-color="#ffdcfa" /><stop
        offset=".28"
        stop-color="#c49eff"
      /><stop offset=".66" stop-color="#7953ef" /><stop
        offset="1"
        stop-color="#261b56"
      />
    </radialGradient>
    <linearGradient id="ring">
      <stop stop-color="#9a80ff" /><stop
        offset=".5"
        stop-color="#f6d7ff"
      /><stop offset="1" stop-color="#9cefe7" />
    </linearGradient>
  </defs>
  <g transform="rotate(-29 230 200)">
    {#each [0, 1, 2, 3, 4, 5] as i}<ellipse
        cx="230"
        cy="200"
        rx={155 + i * 14}
        ry={46 + i * 11}
        fill="none"
        stroke="#bbadff"
        opacity=".26"
      />{/each}
    <circle cx="230" cy="200" r="120" fill="url(#sphere)" />
    <path
      d="M33 200a197 79 0 0 0 394 0"
      stroke="url(#ring)"
      stroke-width="5"
      fill="none"
    />
    <circle cx="92" cy="256" r="13" fill="#91eed4" /><circle
      cx="391"
      cy="152"
      r="9"
      fill="#ffd38d"
    />
  </g>
  <path
    d="M360 270q0 23 22 23-22 0-22 23 0-23-22-23 22 0 22-23M95 60q0 13 13 13-13 0-13 13 0-13-13-13 13 0 13-13"
    fill="white"
  />
</svg>
