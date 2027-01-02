<script lang="ts">
  // Copyright (c) 2026 Adam Ousmer. All rights reserved.
  // Proprietary. No license granted. See LICENSE.md.
  import StudioScene from '../svelte/StudioScene.svelte';

  const hills = new URL('../assets/hills.svg', import.meta.url).href;
</script>

<div class="landscape" aria-hidden="true">
  <img class="hills" src={hills} alt="" />
  <div class="trio"><StudioScene castOnly /></div>
</div>

<style>
  .landscape {
    position:absolute;
    top:calc(-84px - var(--gutter) - env(safe-area-inset-top,0px));
    bottom:0;
    left:50%;
    transform:translateX(-50%);
    width:100cqw;
    pointer-events:none;
    z-index:-1;
    overflow:hidden;
    background:linear-gradient(167deg,var(--bb-sunset-dusk) 0%,var(--bb-sunset-horizon) 50%,var(--bb-sunset-ridge) 85%);
    mask-image:linear-gradient(black 75%,transparent 99%);
  }
  .landscape::after {
    content:"";
    position:absolute;
    inset:0;
    background:linear-gradient(90deg,var(--bb-sunset-shade),transparent 55%),linear-gradient(var(--bb-sunset-shadow),transparent 38%,transparent 65%,color-mix(in srgb, var(--bb-black) 90%, transparent));
  }
  .hills {
    position:absolute;
    inset:0;
    width:100%;
    height:100%;
    --sun-size:clamp(32px,3.1vw,54px);
    background:radial-gradient(circle at 56% 56%,var(--bb-sunset-sun) var(--sun-size),transparent calc(var(--sun-size) + 1px));
  }
  .trio {
    position:absolute;
    z-index:1;
    width:clamp(208px, 25cqw, 320px);
    aspect-ratio:5/4;
    left:calc(50% + min(27%, 330px));
    top:var(--sunset-cast-top, 53%);
    translate:-50% -50%;
    filter:drop-shadow(0 10px 10px var(--bb-sunset-shadow));
  }
  @media(max-width:760px){
    .trio {width:clamp(160px, 46cqw, 225px);left:76%;top:55%}
    .hills {--sun-size:24px;width:154%;left:-24%;background-position:0 32px;background-repeat:no-repeat}
  }
  @media(max-width:420px){
    .trio {left:75%;top:56%}
  }
</style>
