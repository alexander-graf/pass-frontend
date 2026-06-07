<script>
  export let name;
  export let size = 14;
  export let strokeWidth = 1.5;
</script>

<svg
  width={size}
  height={size}
  viewBox="0 0 16 16"
  fill="none"
  stroke="currentColor"
  stroke-width={strokeWidth}
  stroke-linecap="round"
  stroke-linejoin="round"
  aria-hidden="true"
  style="display:inline-block;vertical-align:middle;flex-shrink:0"
>
  {#if name === 'copy'}
    <rect x="5.5" y="1.5" width="8" height="10" rx="1.5"/>
    <rect x="2.5" y="4.5" width="8" height="10" rx="1.5"/>

  {:else if name === 'check'}
    <polyline points="2.5,8.5 5.5,11.5 13.5,4.5"/>

  {:else if name === 'eye'}
    <path d="M1,8 Q4.5,3 8,3 Q11.5,3 15,8 Q11.5,13 8,13 Q4.5,13 1,8 Z"/>
    <circle cx="8" cy="8" r="2.5"/>

  {:else if name === 'eye-off'}
    <path d="M2,4 Q5,3 8,3 Q11.5,3 15,8 Q13,12 10.5,13"/>
    <path d="M6,13.5 Q2.5,12 1,8 Q2,6 3.5,4.5"/>
    <line x1="2" y1="2" x2="14" y2="14"/>
    <circle cx="8" cy="8" r="2.5"/>

  {:else if name === 'pencil'}
    <path d="M11.5,2.5 L13.5,4.5 L5,13 L2.5,13.5 L3,11 Z"/>
    <line x1="9.5" y1="4.5" x2="11.5" y2="6.5"/>

  {:else if name === 'trash'}
    <line x1="2.5" y1="4.5" x2="13.5" y2="4.5"/>
    <path d="M5,4.5 V13 Q5,14 6,14 H10 Q11,14 11,13 V4.5"/>
    <path d="M6.5,4.5 V3 Q6.5,2.5 7,2.5 H9 Q9.5,2.5 9.5,3 V4.5"/>

  {:else if name === 'plus'}
    <line x1="8" y1="2.5" x2="8" y2="13.5"/>
    <line x1="2.5" y1="8" x2="13.5" y2="8"/>

  {:else if name === 'x'}
    <line x1="3" y1="3" x2="13" y2="13"/>
    <line x1="13" y1="3" x2="3" y2="13"/>

  {:else if name === 'chevron-right'}
    <polyline points="5.5,3 10.5,8 5.5,13"/>

  {:else if name === 'chevron-down'}
    <polyline points="3,6 8,11 13,6"/>

  {:else if name === 'chevron-up'}
    <polyline points="3,10 8,5 13,10"/>

  {:else if name === 'external-link'}
    <path d="M7,3 H4 Q2.5,3 2.5,4.5 V12.5 Q2.5,14 4,14 H12 Q13.5,14 13.5,12.5 V9"/>
    <polyline points="10,2.5 13.5,2.5 13.5,6"/>
    <line x1="8" y1="8" x2="13.5" y2="2.5"/>

  {:else if name === 'lock'}
    <rect x="2.5" y="7" width="11" height="7.5" rx="2"/>
    <path d="M5,7 V5 A3,3 0 0,1 11,5 V7"/>
    <circle cx="8" cy="10.5" r="1.5" fill="currentColor" stroke="none"/>

  {:else if name === 'key'}
    <circle cx="5.5" cy="8" r="3.5"/>
    <line x1="9" y1="8" x2="14" y2="8"/>
    <line x1="12" y1="8" x2="12" y2="10.5"/>
    <line x1="14" y1="8" x2="14" y2="10.5"/>

  {:else if name === 'search'}
    <circle cx="7" cy="7" r="4.5"/>
    <line x1="10.5" y1="10.5" x2="13.5" y2="13.5"/>

  {:else if name === 'list'}
    <line x1="3" y1="4.5" x2="13" y2="4.5"/>
    <line x1="3" y1="8" x2="13" y2="8"/>
    <line x1="3" y1="11.5" x2="13" y2="11.5"/>

  {:else if name === 'tree'}
    <line x1="3" y1="3" x2="3" y2="13"/>
    <line x1="3" y1="3" x2="8" y2="3"/>
    <line x1="3" y1="8" x2="7" y2="8"/>
    <line x1="3" y1="13" x2="7" y2="13"/>
    <rect x="7" y="1.5" width="5.5" height="3" rx="1"/>
    <rect x="7" y="6.5" width="5.5" height="3" rx="1"/>
    <rect x="7" y="11.5" width="5.5" height="3" rx="1"/>

  {:else if name === 'dice'}
    <rect x="2" y="2" width="12" height="12" rx="2.5"/>
    <circle cx="5.5" cy="5.5" r="1" fill="currentColor" stroke="none"/>
    <circle cx="10.5" cy="5.5" r="1" fill="currentColor" stroke="none"/>
    <circle cx="5.5" cy="10.5" r="1" fill="currentColor" stroke="none"/>
    <circle cx="10.5" cy="10.5" r="1" fill="currentColor" stroke="none"/>
    <circle cx="8" cy="8" r="1" fill="currentColor" stroke="none"/>

  {:else if name === 'compact'}
    <line x1="3" y1="3.5" x2="13" y2="3.5"/>
    <line x1="3" y1="6.5" x2="13" y2="6.5"/>
    <line x1="3" y1="9.5" x2="13" y2="9.5"/>
    <line x1="3" y1="12.5" x2="13" y2="12.5"/>

  {:else if name === 'refresh'}
    <path d="M13,5.5 A6,6 0 1,0 13.5,9"/>
    <polyline points="13.5,3 13.5,6 10.5,6"/>

  {:else if name === 'shield'}
    <path d="M8,2 L13.5,4.5 L13.5,9 Q13.5,13 8,14.5 Q2.5,13 2.5,9 L2.5,4.5 Z"/>

  {:else if name === 'terminal'}
    <rect x="2" y="3" width="12" height="10" rx="1.5"/>
    <polyline points="4.5,7 7,9 4.5,11"/>
    <line x1="8.5" y1="11" x2="11.5" y2="11"/>

  {:else if name === 'clock'}
    <circle cx="8" cy="8" r="6"/>
    <polyline points="8,5 8,8 10.5,10"/>

  {:else if name === 'bitwarden'}
    <!-- shield outline -->
    <path d="M8,1.5 L13.5,4 L13.5,9 Q13.5,13.5 8,15 Q2.5,13.5 2.5,9 L2.5,4 Z"/>
    <!-- inner B-arc top -->
    <path d="M6,5.5 H9.5 Q11,5.5 11,7 Q11,8.5 9.5,8.5 H6" fill="none"/>
    <!-- inner B-arc bottom -->
    <path d="M6,8.5 H9.5 Q11.5,8.5 11.5,10 Q11.5,11.5 9.5,11.5 H6" fill="none"/>

  {:else if name === 'sync'}
    <path d="M13,5 A6,6 0 0,0 2.5,9"/>
    <path d="M3,11 A6,6 0 0,0 13.5,7"/>
    <polyline points="11,3 13,5 11,7"/>
    <polyline points="5,9 3,11 5,13"/>

  {:else if name === 'settings'}
    <circle cx="8" cy="8" r="2.25"/>
    <path d="M8,1.5 L8,3 M8,13 L8,14.5 M1.5,8 L3,8 M13,8 L14.5,8 M3.4,3.4 L4.5,4.5 M11.5,11.5 L12.6,12.6 M12.6,3.4 L11.5,4.5 M4.5,11.5 L3.4,12.6"/>

  {:else if name === 'eye-slash'}
    <path d="M2,4 Q5,3 8,3 Q11.5,3 15,8 Q13,12 10.5,13"/>
    <path d="M6,13.5 Q2.5,12 1,8 Q2,6 3.5,4.5"/>
    <line x1="2" y1="2" x2="14" y2="14"/>

  {/if}
</svg>
