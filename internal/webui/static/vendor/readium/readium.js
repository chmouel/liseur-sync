var hp=Object.create;var _r=Object.defineProperty;var dp=Object.getOwnPropertyDescriptor;var up=Object.getOwnPropertyNames;var mp=Object.getPrototypeOf,pp=Object.prototype.hasOwnProperty;var Ie=(i,e,t)=>()=>{if(t)throw t[0];try{return i&&(e=i(i=0)),e}catch(o){throw t=[o],o}};var hi=(i,e)=>()=>{try{return e||i((e={exports:{}}).exports,e),e.exports}catch(t){throw e=0,t}},_=(i,e)=>{for(var t in e)_r(i,t,{get:e[t],enumerable:!0})},gp=(i,e,t,o)=>{if(e&&typeof e=="object"||typeof e=="function")for(let n of up(e))!pp.call(i,n)&&n!==t&&_r(i,n,{get:()=>e[n],enumerable:!(o=dp(e,n))||o.enumerable});return i};var fp=(i,e,t)=>(t=i!=null?hp(mp(i)):{},gp(e||!i||!i.__esModule?_r(t,"default",{value:i,enumerable:!0}):t,i));var ad={};_(ad,{default:()=>Rg});var Rg,sd=Ie(()=>{Rg=`/*!
 * Readium CSS v.2.0.5
 * Copyright (c) 2017\u20132026. Readium Foundation. All rights reserved.
 * Use of this source code is governed by a BSD-style license which is detailed in the
 * LICENSE file present in the project repository where this source code is maintained.
 * Core maintainer: Jiminy Panoz <jiminy.panoz@edrlab.org> 
 * Contributors: 
 * Daniel Weck
 * Hadrien Gardeur
 * Innovimax
 * L. Le Meur
 * Mickae\u0308l Menu
 * k_taka
 */

@namespace url("http://www.w3.org/1999/xhtml");

@namespace epub url("http://www.idpf.org/2007/ops");

@namespace m url("http://www.w3.org/1998/Math/MathML");

@namespace svg url("http://www.w3.org/2000/svg");

@-ms-viewport{
  width:device-width;
}

@viewport{
  width:device-width;
  zoom:1;
}

:root{

  --RS__sans-serif-ja-v:'Hiragino Sans', 'Hiragino Kaku Gothic ProN', 'Hiragino Kaku Gothic Pro', '\u30D2\u30E9\u30AE\u30CE\u89D2\u30B4 W3', 'YuGothic', 'Yu Gothic Medium', 'BIZ UDGothic', 'Yu Gothic', '\uFF2D\uFF33\u30B4\u30B7\u30C3\u30AF', 'MS Gothic', sans-serif;

  --RS__serif-ja-v:'Hiragino Mincho ProN', 'Hiragino Mincho Pro', 'YuMincho', 'BIZ UDMincho', 'Yu Mincho', '\uFF2D\uFF33\u660E\u671D', 'MS Mincho', serif;

  --RS__sans-serif-ja:'Hiragino Sans', 'Hiragino Kaku Gothic ProN', 'Hiragino Kaku Gothic Pro', '\u30D2\u30E9\u30AE\u30CE\u89D2\u30B4 W3', 'YuGothic', 'Yu Gothic Medium', 'BIZ UDPGothic', 'Yu Gothic', '\uFF2D\uFF33 \uFF30\u30B4\u30B7\u30C3\u30AF', 'MS PGothic', sans-serif;

  --RS__serif-ja:'Hiragino Mincho ProN', 'Hiragino Mincho Pro', 'YuMincho', 'BIZ UDPMincho', 'Yu Mincho', '\uFF2D\uFF33 \uFF30\u660E\u671D', 'MS PMincho', serif;

  --RS__monospaceTf:ui-monospace, 'Andale Mono', 'Cascadia Code', 'Source Code Pro', Menlo, Consolas, 'DejaVu Sans Mono', monospace;

  --RS__humanistTf:Seravek, Calibri, 'Gill Sans Nova', Roboto, Ubuntu, 'DejaVu Sans', source-sans-pro, sans-serif;

  --RS__sansTf:-ui-sans-serif, -apple-system, system-ui, BlinkMacSystemFont, 'Segoe UI Variable', 'Segoe UI', Inter, Roboto, 'Helvetica Neue', 'Arial Nova', 'Liberation Sans', Arial, sans-serif;

  --RS__modernTf:Athelas, Constantia, Charter, 'Bitstream Charter', Cambria, 'Georgia Pro', Georgia, serif;

  --RS__oldStyleTf:'Iowan Old Style', Sitka, 'Sitka Text', Palatino, 'Book Antiqua', 'URW Palladio L', P052, serif;

  --RS__zh-HK-lineHeightCompensation:1.167;

  --RS__zh-HK-baseFontFamily:'\u65B9\u9AD4', 'PingFang HK', '\u65B9\u9AD4', 'PingFang TC', '\u9ED1\u9AD4', 'Heiti TC', 'Microsoft JhengHei UI', 'Microsoft JhengHei', Roboto, Noto, 'Noto Sans CJK TC', sans-serif;

  --RS__zh-TW-lineHeightCompensation:1.167;

  --RS__zh-TW-baseFontFamily:'\u65B9\u9AD4', 'PingFang TC', '\u9ED1\u9AD4', 'Heiti TC', 'Microsoft JhengHei UI', 'Microsoft JhengHei', Roboto, Noto, 'Noto Sans CJK TC', sans-serif;

  --RS__zh-Hant-lineHeightCompensation:1.167;

  --RS__zh-Hant-baseFontFamily:'\u65B9\u9AD4', 'PingFang TC', '\u9ED1\u9AD4', 'Heiti TC', 'Microsoft JhengHei UI', 'Microsoft JhengHei', Roboto, Noto, 'Noto Sans CJK TC', sans-serif;

  --RS__zh-lineHeightCompensation:1.167;

  --RS__zh-baseFontFamily:'\u65B9\u4F53', 'PingFang SC', '\u9ED1\u4F53', 'Heiti SC', 'Microsoft JhengHei UI', 'Microsoft JhengHei', Roboto, Noto, 'Noto Sans CJK SC', sans-serif;

  --RS__th-lineHeightCompensation:1.067;

  --RS__th-baseFontFamily:Thonburi, 'Leelawadee UI', 'Cordia New', Roboto, Noto, 'Noto Sans Thai', sans-serif;

  --RS__te-baseFontFamily:'Kohinoor Telugu', 'Telugu Sangam MN', 'Nirmala UI', Gautami, Roboto, Noto, 'Noto Sans Telugu', sans-serif;

  --RS__ta-lineHeightCompensation:1.067;

  --RS__ta-baseFontFamily:'Tamil Sangam MN', 'Nirmala UI', Latha, Roboto, Noto, 'Noto Sans Tamil', sans-serif;

  --RS__si-lineHeightCompensation:1.167;

  --RS__si-baseFontFamily:'Sinhala Sangam MN', 'Nirmala UI', 'Iskoola Pota', Roboto, Noto, 'Noto Sans Sinhala', sans-serif;

  --RS__pa-lineHeightCompensation:1.1;

  --RS__pa-baseFontFamily:'Gurmukhi MN', 'Nirmala UI', Kartika, Roboto, Noto, 'Noto Sans Gurmukhi', sans-serif;

  --RS__or-lineHeightCompensation:1.167;

  --RS__or-baseFontFamily:'Oriya Sangam MN', 'Nirmala UI', Kalinga, Roboto, Noto, 'Noto Sans Oriya', sans-serif;

  --RS__ml-lineHeightCompensation:1.067;

  --RS__ml-baseFontFamily:'Malayalam Sangam MN', 'Nirmala UI', Kartika, Roboto, Noto, 'Noto Sans Malayalam', sans-serif;

  --RS__lo-baseFontFamily:'Lao Sangam MN', 'Leelawadee UI', 'Lao UI', Roboto, Noto, 'Noto Sans Lao', sans-serif;

  --RS__ko-lineHeightCompensation:1.167;

  --RS__ko-baseFontFamily:'Nanum Gothic', 'Apple SD Gothic Neo', 'Malgun Gothic', Roboto, Noto, 'Noto Sans CJK KR', sans-serif;

  --RS__kn-lineHeightCompensation:1.1;

  --RS__kn-baseFontFamily:'Kannada Sangam MN', 'Nirmala UI', Tunga, Roboto, Noto, 'Noto Sans Kannada', sans-serif;

  --RS__km-lineHeightCompensation:1.067;

  --RS__km-baseFontFamily:'Khmer Sangam MN', 'Leelawadee UI', 'Khmer UI', Roboto, Noto, 'Noto Sans Khmer', sans-serif;

  --RS__ja-lineHeightCompensation:1.167;

  --RS__ja-baseFontFamily:YuGothic, 'Hiragino Maru Gothic ProN', 'Hiragino Sans', 'Yu Gothic UI', 'Meiryo UI', 'MS Gothic', Roboto, Noto, 'Noto Sans CJK JP', sans-serif;

  --RS__iu-baseFontFamily:'Euphemia UCAS', Euphemia, Roboto, Noto, 'Noto Sans Canadian Aboriginal', sans-serif;

  --RS__hy-baseFontFamily:Mshtakan, Sylfaen, Roboto, Noto, 'Noto Serif Armenian', serif;

  --RS__hi-lineHeightCompensation:1.1;

  --RS__hi-baseFontFamily:'Kohinoor Devanagari', 'Devanagari Sangam MN', Kokila, 'Nirmala UI', Roboto, Noto, 'Noto Sans Devanagari', sans-serif;

  --RS__he-lineHeightCompensation:1.1;

  --RS__he-baseFontFamily:'New Peninim MT', 'Arial Hebrew', Gisha, 'Times New Roman', Roboto, Noto, 'Noto Sans Hebrew', sans-serif;

  --RS__gu-lineHeightCompensation:1.167;

  --RS__gu-baseFontFamily:'Gujarati Sangam MN', 'Nirmala UI', Shruti, Roboto, Noto, 'Noto Sans Gujarati', sans-serif;

  --RS__fa-baseFontFamily:'Geeza Pro', 'Arabic Typesetting', Roboto, Noto, 'Noto Naskh Arabic', 'Times New Roman', serif;

  --RS__chr-lineHeightCompensation:1.167;

  --RS__chr-baseFontFamily:'Plantagenet Cherokee', Roboto, Noto, 'Noto Sans Cherokee';

  --RS__bo-baseFontFamily:Kailasa, 'Microsoft Himalaya', Roboto, Noto, 'Noto Sans Tibetan', sans-serif;

  --RS__bn-lineHeightCompensation:1.067;

  --RS__bn-baseFontFamily:'Kohinoor Bangla', 'Bangla Sangam MN', Vrinda, Roboto, Noto, 'Noto Sans Bengali', sans-serif;

  --RS__ar-baseFontFamily:'Geeza Pro', 'Arabic Typesetting', Roboto, Noto, 'Noto Naskh Arabic', 'Times New Roman', serif;

  --RS__am-lineHeightCompensation:1.167;

  --RS__am-baseFontFamily:Kefa, Nyala, Roboto, Noto, 'Noto Sans Ethiopic', serif;

  --RS__latin-lineHeightCompensation:1;

  --RS__latin-baseFontFamily:var(--RS__oldStyleTf);
  --RS__baseFontFamily:var(--RS__latin-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__latin-lineHeightCompensation);
  --RS__baseLineHeight:calc(1.5 * var(--RS__lineHeightCompensation));

  --RS__selectionTextColor:inherit;

  --RS__selectionBackgroundColor:#b4d8fe;

  --RS__visitedColor:#551A8B;

  --RS__linkColor:#0000EE;

  --RS__textColor:#121212;

  --RS__backgroundColor:#FFFFFF;
  color:var(--RS__textColor) !important;

  background-color:var(--RS__backgroundColor) !important;
}

::-moz-selection{
  color:var(--RS__selectionTextColor);
  background-color:var(--RS__selectionBackgroundColor);
}

::selection{
  color:var(--RS__selectionTextColor);
  background-color:var(--RS__selectionBackgroundColor);
}

html{
  font-family:var(--RS__baseFontFamily);
  line-height:1.6;
  line-height:var(--RS__baseLineHeight);
  text-rendering:optimizelegibility;
}

h1, h2, h3{
  line-height:normal;
}

:lang(ja),
:lang(zh),
:lang(ko){
  word-wrap:break-word;
  -webkit-line-break:strict;
  -epub-line-break:strict;
  line-break:strict;
}

math{
  font-family:"Latin Modern Math", "STIX Two Math", "XITS Math", "STIX Math", "Libertinus Math", "TeX Gyre Termes Math", "TeX Gyre Bonum Math", "TeX Gyre Schola", "DejaVu Math TeX Gyre", "TeX Gyre Pagella Math", "Asana Math", "Cambria Math", "Lucida Bright Math", "Minion Math", STIXGeneral, STIXSizeOneSym, Symbol, "Times New Roman", serif;
}

:lang(am){
  --RS__baseFontFamily:var(--RS__am-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__am-lineHeightCompensation);
}

:lang(ar){
  --RS__baseFontFamily:var(--RS__ar-baseFontFamily);
}

:lang(bn){
  --RS__baseFontFamily:var(--RS__bn-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__bn-lineHeightCompensation);
}

:lang(bo){
  --RS__baseFontFamily:var(--RS__bo-baseFontFamily);
}

:lang(chr){
  --RS__baseFontFamily:var(--RS__chr-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__chr-lineHeightCompensation);
}

:lang(fa){
  --RS__baseFontFamily:var(--RS__fa-baseFontFamily);
}

:lang(gu){
  --RS__baseFontFamily:var(--RS__gu-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__gu-lineHeightCompensation);
}

:lang(he){
  --RS__baseFontFamily:var(--RS__he-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__he-lineHeightCompensation);
}

:lang(hi){
  --RS__baseFontFamily:var(--RS__hi-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__hi-lineHeightCompensation);
}

:lang(hy){
  --RS__baseFontFamily:var(--RS__hy-baseFontFamily);
}

:lang(iu){
  --RS__baseFontFamily:var(--RS__iu-baseFontFamily);
}

:lang(ja){
  --RS__baseFontFamily:var(--RS__ja-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__ja-lineHeightCompensation);
}

:lang(km){
  --RS__baseFontFamily:var(--RS__km-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__km-lineHeightCompensation);
}

:lang(kn){
  --RS__baseFontFamily:var(--RS__kn-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__kn-lineHeightCompensation);
}

:lang(ko){
  --RS__baseFontFamily:var(--RS__ko-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__ko-lineHeightCompensation);
}

:lang(lo){
  --RS__baseFontFamily:var(--RS__lo-baseFontFamily);
}

:lang(ml){
  --RS__baseFontFamily:var(--RS__ml-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__ml-lineHeightCompensation);
}

:lang(or){
  --RS__baseFontFamily:var(--RS__or-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__or-lineHeightCompensation);
}

:lang(pa){
  --RS__baseFontFamily:var(--RS__pa-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__pa-lineHeightCompensation);
}

:lang(si){
  --RS__baseFontFamily:var(--RS__si-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__si-lineHeightCompensation);
}

:lang(ta){
  --RS__baseFontFamily:var(--RS__ta-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__ta-lineHeightCompensation);
}

:lang(te){
  --RS__baseFontFamily:var(--RS__te-baseFontFamily);
}

:lang(th){
  --RS__baseFontFamily:var(--RS__th-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__th-lineHeightCompensation);
}

:lang(zh){
  --RS__baseFontFamily:var(--RS__zh-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__zh-lineHeightCompensation);
}

:lang(zh-Hant){
  --RS__baseFontFamily:var(--RS__zh-Hant-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__zh-Hant-lineHeightCompensation);
}

:lang(zh-TW){
  --RS__baseFontFamily:var(--RS__zh-TW-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__zh-TW-lineHeightCompensation);
}

:lang(zh-HK){
  --RS__baseFontFamily:var(--RS__zh-HK-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__zh-HK-lineHeightCompensation);
}

body{
  widows:2;
  orphans:2;
}

figcaption, th, td{
  widows:1;
  orphans:1;
}

h2, h3, h4, h5, h6, dt,
hr, caption{
  -webkit-column-break-after:avoid;
  page-break-after:avoid;
  break-after:avoid;
}

h1, h2, h3, h4, h5, h6, dt,
figure, tr{
  -webkit-column-break-inside:avoid;
  page-break-inside:avoid;
  break-inside:avoid;
}

body{
  -webkit-hyphenate-character:"\\002D";
  -moz-hyphenate-character:"\\002D";
  -ms-hyphenate-character:"\\002D";
  hyphenate-character:"\\002D";
  -webkit-hyphenate-limit-lines:3;
  -ms-hyphenate-limit-lines:3;
  hyphenate-limit-lines:3;
}

h1, h2, h3, h4, h5, h6, dt,
figcaption, pre, caption, address,
center, code, var{
  -ms-hyphens:none;
  -moz-hyphens:none;
  -webkit-hyphens:none;
  -epub-hyphens:none;
  hyphens:none;
}

body{
  font-variant-numeric:oldstyle-nums proportional-nums;
}

:lang(ja) body,
:lang(zh) body,
:lang(ko) body{
  font-variant-numeric:lining-nums proportional-nums;
}

h1, h2, h3, h4, h5, h6, dt{
  font-variant-numeric:lining-nums proportional-nums;
}

table{
  font-variant-numeric:lining-nums tabular-nums;
}

code, var{
  font-variant-ligatures:none;
  font-variant-numeric:lining-nums tabular-nums slashed-zero;
}

rt{
  font-variant-east-asian:ruby;
}

:lang(ar){
  font-variant-ligatures:common-ligatures;
}

:lang(ko){
  font-kerning:normal;
}

hr{
  color:inherit;
  border-color:currentcolor;
}

table, th, td{
  border-color:currentcolor;
}

figure, blockquote{
  margin:1em 5%;
}

ul, ol{
  padding-left:5%;
}

dd{
  margin-left:5%;
}

pre{
  white-space:pre-wrap;
  -ms-tab-size:2;
  -moz-tab-size:2;
  -webkit-tab-size:2;
  tab-size:2;
}

abbr[title], acronym[title]{
  text-decoration:dotted underline;
}

nobr wbr{
  white-space:normal;
}

ruby > rt, ruby > rp{
  -webkit-user-select:none;
  -moz-user-select:none;
  -ms-user-select:none;
  user-select:none;
}

*:lang(ja):not(:lang(ja-Latn)):not(:lang(ja-Cyrl)),
*:lang(zh):not(:lang(zh-Latn)):not(:lang(zh-Cyrl)),
*:lang(ko):not(:lang(ko-Latn)):not(:lang(ko-Cyrl)),
:lang(ja):not(:lang(ja-Latn)):not(:lang(ja-Cyrl)) cite, 
:lang(ja):not(:lang(ja-Latn)):not(:lang(ja-Cyrl)) dfn, 
:lang(ja):not(:lang(ja-Latn)):not(:lang(ja-Cyrl)) em, 
:lang(ja):not(:lang(ja-Latn)):not(:lang(ja-Cyrl)) i,
:lang(zh):not(:lang(zh-Latn)):not(:lang(zh-Cyrl)) cite, 
:lang(zh):not(:lang(zh-Latn)):not(:lang(zh-Cyrl)) dfn, 
:lang(zh):not(:lang(zh-Latn)):not(:lang(zh-Cyrl)) em, 
:lang(zh):not(:lang(zh-Latn)):not(:lang(zh-Cyrl)) i,
:lang(ko):not(:lang(ko-Latn)):not(:lang(ko-Cyrl)) cite, 
:lang(ko):not(:lang(ko-Latn)):not(:lang(ko-Cyrl)) dfn, 
:lang(ko):not(:lang(ko-Latn)):not(:lang(ko-Cyrl)) em, 
:lang(ko):not(:lang(ko-Latn)):not(:lang(ko-Cyrl)) i{
  font-style:normal;
}

:lang(ja) a,
:lang(zh) a,
:lang(ko) a{
  text-decoration:none;
}

:root{
  --RS__maxMediaWidth:100%;
  --RS__maxMediaHeight:95vh;
  --RS__boxSizingMedia:border-box;
  --RS__boxSizingTable:border-box;
}

a, a span, span a, h1, h2, h3, h4, h5, h6{
  word-wrap:break-word;
}

div{
  max-width:var(--RS__maxMediaWidth);
}

img, svg|svg, video{
  object-fit:contain;

  width:auto;
  height:auto;
  max-width:var(--RS__maxMediaWidth);
  max-height:var(--RS__maxMediaHeight) !important;
  box-sizing:var(--RS__boxSizingMedia);
  -webkit-column-break-inside:avoid;
  page-break-inside:avoid;
  break-inside:avoid;
}

@supports (zoom: 1) and (not ((-webkit-column-axis: horizontal) and (-webkit-column-progression: normal))){

  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] img,
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] svg|svg,
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] video{
    zoom:calc(100% / var(--USER__fontSize));
  }
}

audio{
    max-width:100%;
    -webkit-column-break-inside:avoid;
    page-break-inside:avoid;
    break-inside:avoid;
  }

table{
  max-width:var(--RS__maxMediaWidth);
  box-sizing:var(--RS__boxSizingTable);
}`});var ld={};_(ld,{default:()=>Pg});var Pg,cd=Ie(()=>{Pg=`/*!
 * Readium CSS v.2.0.5
 * Copyright (c) 2017\u20132026. Readium Foundation. All rights reserved.
 * Use of this source code is governed by a BSD-style license which is detailed in the
 * LICENSE file present in the project repository where this source code is maintained.
 * Core maintainer: Jiminy Panoz <jiminy.panoz@edrlab.org> 
 * Contributors: 
 * Daniel Weck
 * Hadrien Gardeur
 * Innovimax
 * L. Le Meur
 * Mickae\u0308l Menu
 * k_taka
 */

@namespace url("http://www.w3.org/1999/xhtml");

@namespace epub url("http://www.idpf.org/2007/ops");

@namespace m url("http://www.w3.org/1998/Math/MathML");

@namespace svg url("http://www.w3.org/2000/svg");

:root{
  --RS__compFontFamily:var(--RS__baseFontFamily);
  --RS__codeFontFamily:var(--RS__monospaceTf);

  --RS__typeScale:1.125;
  --RS__baseFontSize:100%;

  --RS__flowSpacing:1.5rem;
  --RS__paraSpacing:0;
  --RS__paraIndent:1em;

  --RS__linkColor:#0000EE;
  --RS__visitedColor:#551A8B;

  --RS__primaryColor:;
  --RS__secondaryColor:;
}

body{
  font-size:var(--RS__baseFontSize);
  text-align:justify;
}

h1, h2, h3, h4, h5, h6{
  font-family:var(--RS__compFontFamily);
  text-align:right;
}

blockquote, figure, p, pre,
aside, footer, form, hr{
  margin-top:var(--RS__flowSpacing);
  margin-bottom:var(--RS__flowSpacing);
}

p{
  margin-top:var(--RS__paraSpacing);
  margin-bottom:var(--RS__paraSpacing);
  text-indent:var(--RS__paraIndent);
}

h1 + p, h2 + p, h3 + p, h4 + p, h5 + p, h6 + p,
hr + p{
  text-indent:0;
}

pre{
  font-family:var(--RS__codeFontFamily);
}

code, kbd, samp, tt{
  font-family:var(--RS__codeFontFamily);
}

sub, sup{
  position:relative;
  font-size:67.5%;
  line-height:1;
}

sub{
  bottom:-0.2ex;
}

sup{
  bottom:0;
}

:link{
  color:var(--RS__linkColor);
}

:visited{
  color:var(--RS__visitedColor);
}

h1{
  margin-top:calc(var(--RS__flowSpacing) * 2);
  margin-bottom:calc(var(--RS__flowSpacing) * 2);
  font-size:calc(((1em * var(--RS__typeScale)) * var(--RS__typeScale)) * var(--RS__typeScale));
}

h2{
  margin-top:calc(var(--RS__flowSpacing) * 2);
  margin-bottom:var(--RS__flowSpacing);
  font-size:calc((1em * var(--RS__typeScale)) * var(--RS__typeScale));
}

h3{
  margin-top:var(--RS__flowSpacing);
  margin-bottom:var(--RS__flowSpacing);
  font-size:calc(1em * var(--RS__typeScale));
}

h4{
  margin-top:var(--RS__flowSpacing);
  margin-bottom:var(--RS__flowSpacing);
  font-size:1em;
}

h5{
  margin-top:var(--RS__flowSpacing);
  margin-bottom:var(--RS__flowSpacing);
  font-size:smaller;
}

h6{
  margin-top:var(--RS__flowSpacing);
  margin-bottom:0;
  font-size:smaller;
  font-weight:normal;
}

dl, ol, ul{
  margin-top:var(--RS__flowSpacing);
  margin-bottom:var(--RS__flowSpacing);
}

table{
  margin:var(--RS__flowSpacing) 0;
  border:1px solid currentcolor;
  border-collapse:collapse;
  empty-cells:show;
}

thead, tbody, tfoot, table > tr{
  vertical-align:top;
}

th{
  text-align:initial;
}

th, td{
  padding:4px;
  border:1px solid currentcolor;
}`});var hd={};_(hd,{default:()=>Eg});var Eg,dd=Ie(()=>{Eg=`/*!
 * Readium CSS v.2.0.5
 * Copyright (c) 2017\u20132026. Readium Foundation. All rights reserved.
 * Use of this source code is governed by a BSD-style license which is detailed in the
 * LICENSE file present in the project repository where this source code is maintained.
 * Core maintainer: Jiminy Panoz <jiminy.panoz@edrlab.org> 
 * Contributors: 
 * Daniel Weck
 * Hadrien Gardeur
 * Innovimax
 * L. Le Meur
 * Mickae\u0308l Menu
 * k_taka
 */

@namespace url("http://www.w3.org/1999/xhtml");

@namespace epub url("http://www.idpf.org/2007/ops");

@namespace m url("http://www.w3.org/1998/Math/MathML");

@namespace svg url("http://www.w3.org/2000/svg");

:root{

  --RS__viewportWidth:100%;

  --RS__pageGutter:0;

  --RS__defaultLineLength:100%;

  --RS__colGap:0;

  --RS__colCount:1;

  --RS__colWidth:100vw;
}

@page{
  margin:0 !important;
}

:root{
  position:relative;

  -webkit-column-width:var(--RS__colWidth);
  -moz-column-width:var(--RS__colWidth);
  column-width:var(--RS__colWidth);
  -webkit-column-count:var(--RS__colCount);
  -moz-column-count:var(--RS__colCount);
  column-count:var(--RS__colCount);

  -webkit-column-gap:var(--RS__colGap);
  -moz-column-gap:var(--RS__colGap);
  column-gap:var(--RS__colGap);
  -moz-column-fill:auto;
  column-fill:auto;
  width:var(--RS__viewportWidth);
  height:100vh;
  max-width:var(--RS__viewportWidth);
  max-height:100vh;
  min-width:var(--RS__viewportWidth);
  min-height:100vh;
  padding:0 !important;
  margin:0 !important;
  font-size:1rem !important;
  box-sizing:border-box;
  -webkit-touch-callout:none;
}

body{
  width:100%;
  max-width:var(--RS__defaultLineLength) !important;
  margin:0 auto !important;
  box-sizing:border-box;
}

:root:not([style*="readium-scroll-on"]) body{
  padding:0 var(--RS__pageGutter) !important;
}

:root:not([style*="readium-noOverflow-on"]) body{
  overflow:hidden;
}

@supports (overflow: clip){

   :root:not([style*="readium-noOverflow-on"]){
      overflow:clip;
   }

   :root:not([style*="readium-noOverflow-on"]) body{
      overflow:clip;
      overflow-clip-margin:content-box;
   }
}

:root[style*="readium-scroll-on"]{
  -webkit-columns:auto auto !important;
  -moz-columns:auto auto !important;
  columns:auto auto !important;
  width:auto !important;
  height:auto !important;
  max-width:none !important;
  max-height:none !important;
  min-width:0 !important;
  min-height:0 !important;
}

:root[style*="readium-scroll-on"] body{
  max-width:var(--RS__defaultLineLength) !important;
  box-sizing:border-box !important;
}

:root[style*="readium-scroll-on"]:not([style*="readium-noOverflow-on"]) body{
  overflow:auto;
}

@supports (overflow: clip){

  :root[style*="readium-scroll-on"]:not([style*="readium-noOverflow-on"]){
     overflow:auto;
  }

  :root[style*="readium-scroll-on"]:not([style*="readium-noOverflow-on"]) body{
     overflow:clip;
  }
}

:root[style*="readium-scroll-on"][style*="--RS__scrollPaddingTop"] body{
  padding-top:var(--RS__scrollPaddingTop) !important;
}

:root[style*="readium-scroll-on"][style*="--RS__scrollPaddingBottom"] body{
  padding-bottom:var(--RS__scrollPaddingBottom) !important;
}

:root[style*="readium-scroll-on"][style*="--RS__scrollPaddingLeft"] body{
  padding-left:var(--RS__scrollPaddingLeft) !important;
}

:root[style*="readium-scroll-on"][style*="--RS__scrollPaddingRight"] body{
  padding-right:var(--RS__scrollPaddingRight) !important;
}

:root[style*="--USER__backgroundColor"]{
  background-color:var(--USER__backgroundColor) !important;
}

:root[style*="--USER__backgroundColor"] *{
  background-color:transparent !important;
}

:root[style*="--USER__textColor"]{
  color:var(--USER__textColor) !important;
}

:root[style*="--USER__textColor"] *:not(a){
  color:inherit !important;
  background-color:transparent !important;
  border-color:currentcolor !important;
}

:root[style*="--USER__textColor"] svg text{
  fill:currentcolor !important;
  stroke:none !important;
}

:root[style*="--USER__linkColor"] a:link,
:root[style*="--USER__linkColor"] a:link *{
  color:var(--USER__linkColor) !important;
}

:root[style*="--USER__visitedColor"] a:visited,
:root[style*="--USER__visitedColor"] a:visited *{
  color:var(--USER__visitedColor) !important;
}

:root[style*="--USER__selectionBackgroundColor"][style*="--USER__selectionTextColor"] ::-moz-selection{
  color:var(--USER__selectionTextColor) !important;
  background-color:var(--USER__selectionBackgroundColor) !important;
}

:root[style*="--USER__selectionBackgroundColor"][style*="--USER__selectionTextColor"] ::selection{
  color:var(--USER__selectionTextColor) !important;
  background-color:var(--USER__selectionBackgroundColor) !important;
}

:root[style*="--USER__colCount"]{
  -webkit-column-count:var(--USER__colCount);
  -moz-column-count:var(--USER__colCount);
  column-count:var(--USER__colCount);

  --RS__colWidth:auto;
}

:root[style*="--USER__colCount: 0"],
:root[style*="--USER__colCount:0"]{
  -webkit-column-count:1;
  -moz-column-count:1;
  column-count:1;
}

:root[style*="--USER__colCount: 0"],
:root[style*="--USER__colCount:0"],
:root[style*="--USER__colCount: 1"],
:root[style*="--USER__colCount:1"]{
  --RS__colWidth:100vw;
}

:root[style*="--USER__lineLength"] body{
    max-width:var(--USER__lineLength) !important;
  }

:root[style*="--USER__textAlign"]{
  text-align:var(--USER__textAlign);
}

:root[style*="--USER__textAlign"] body,
:root[style*="--USER__textAlign"] p:not(
  blockquote p,
  figcaption p,
  header p,
  hgroup p,
  :root[style*="readium-experimentalHeaderFiltering-on"] p[class*="title"],
  :root[style*="readium-experimentalHeaderFiltering-on"] div:has(+ *) > h1 + p,
  :root[style*="readium-experimentalHeaderFiltering-on"] div:has(+ *) > p:has(+ h1)
),
:root[style*="--USER__textAlign"] li,
:root[style*="--USER__textAlign"] dd{
  text-align:var(--USER__textAlign) !important;
  -moz-text-align-last:auto !important;
  -epub-text-align-last:auto !important;
  text-align-last:auto !important;
}

:root[style*="--USER__fontFamily"]{
  font-family:var(--USER__fontFamily) !important;
}

:root[style*="--USER__fontFamily"] *{
  font-family:revert !important;
}

:root:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] body{
  zoom:var(--USER__fontSize) !important;
}

:root:not([style*="readium-deprecatedFontSize-on"])[style*="readium-iOSPatch-on"][style*="--USER__fontSize"] body{
  -webkit-text-size-adjust:var(--USER__fontSize) !important;
}

@supports selector(figure:has(> img)){

  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] figure:has(> img),
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] figure:has(> video),
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] figure:has(> svg),
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] figure:has(> canvas),
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] figure:has(> iframe),
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] figure:has(> audio),
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] div:has(> img:only-child),
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] div:has(> video:only-child),
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] div:has(> svg:only-child),
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] div:has(> canvas:only-child),
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] div:has(> iframe:only-child),
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] div:has(> audio:only-child),
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] table{
    zoom:calc(100% / var(--USER__fontSize)) !important;
  }

  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] figcaption,
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] caption,
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] td,
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] th{
    zoom:var(--USER__fontSize) !important;
  }
}

@supports not (zoom: 1){

  :root[style*="--USER__fontSize"]{
    font-size:var(--USER__fontSize) !important;
  }
}

:root[style*="readium-deprecatedFontSize-on"][style*="--USER__fontSize"]{
  font-size:var(--USER__fontSize) !important;
}

:root[style*="--USER__lineHeight"]{
  line-height:var(--USER__lineHeight) !important;
}

:root[style*="--USER__lineHeight"] body,
:root[style*="--USER__lineHeight"] p,
:root[style*="--USER__lineHeight"] li,
:root[style*="--USER__lineHeight"] div{
  line-height:var(--USER__lineHeight) !important;
}

:root[style*="--USER__paraSpacing"] p{
  margin-top:var(--USER__paraSpacing) !important;
  margin-bottom:var(--USER__paraSpacing) !important;
}

:root[style*="--USER__paraIndent"] p:not(
  blockquote p,
  figcaption p,
  header p,
  hgroup p,
  :root[style*="readium-experimentalHeaderFiltering-on"] p[class*="title"],
  :root[style*="readium-experimentalHeaderFiltering-on"] div:has(+ *) > h1 + p,
  :root[style*="readium-experimentalHeaderFiltering-on"] div:has(+ *) > p:has(+ h1)
){
  text-indent:var(--USER__paraIndent) !important;
}

:root[style*="--USER__paraIndent"] p *{
  text-indent:0 !important;
}

:root[style*="--USER__wordSpacing"] h1,
:root[style*="--USER__wordSpacing"] h2,
:root[style*="--USER__wordSpacing"] h3,
:root[style*="--USER__wordSpacing"] h4,
:root[style*="--USER__wordSpacing"] h5,
:root[style*="--USER__wordSpacing"] h6,
:root[style*="--USER__wordSpacing"] p,
:root[style*="--USER__wordSpacing"] li,
:root[style*="--USER__wordSpacing"] div,
:root[style*="--USER__wordSpacing"] dt,
:root[style*="--USER__wordSpacing"] dd{
  word-spacing:var(--USER__wordSpacing) !important;
}

:root[style*="--USER__ligatures"]{
  font-variant-ligatures:var(--USER__ligatures) !important;
}

:root[style*="--USER__ligatures"] *{
  font-variant-ligatures:inherit !important;
}

:root[style*="--USER__fontWeight"] body{
  font-weight:var(--USER__fontWeight) !important;
}

:root[style*="--USER__fontWeight"] b,
:root[style*="--USER__fontWeight"] strong{
  font-weight:bolder;
}

:root[style*="--USER__fontWidth"] body{
  font-stretch:var(--USER__fontWidth) !important;
}

:root[style*="--USER__fontOpticalSizing"] body{
  font-optical-sizing:var(--USER__fontOpticalSizing) !important;
}

:root[style*="readium-blend-on"] svg,
:root[style*="readium-blend-on"] img{
  background-color:transparent !important;
  mix-blend-mode:multiply !important;
}

:root[style*="--USER__darkenImages"] img{
  -webkit-filter:brightness(var(--USER__darkenImages)) !important;
  filter:brightness(var(--USER__darkenImages)) !important;
}

:root[style*="readium-darken-on"] img{
  -webkit-filter:brightness(80%) !important;
  filter:brightness(80%) !important;
}

:root[style*="--USER__invertImages"] img{
  -webkit-filter:invert(var(--USER__invertImages)) !important;
  filter:invert(var(--USER__invertImages)) !important;
}

:root[style*="readium-invert-on"] img{
  -webkit-filter:invert(100%) !important;
  filter:invert(100%) !important;
}

:root[style*="--USER__darkenImages"][style*="--USER__invertImages"] img{
  -webkit-filter:brightness(var(--USER__darkenImages)) invert(var(--USER__invertImages)) !important;
  filter:brightness(var(--USER__darkenImages)) invert(var(--USER__invertImages)) !important;
}

:root[style*="readium-darken-on"][style*="--USER__invertImages"] img{
  -webkit-filter:brightness(80%) invert(var(--USER__invertImages)) !important;
  filter:brightness(80%) invert(var(--USER__invertImages)) !important;
}

:root[style*="--USER__darkenImages"][style*="readium-invert-on"] img{
  -webkit-filter:brightness(var(--USER__darkenImages)) invert(100%) !important;
  filter:brightness(var(--USER__darkenImages)) invert(100%) !important;
}

:root[style*="readium-darken-on"][style*="readium-invert-on"] img{
  -webkit-filter:brightness(80%) invert(100%) !important;
  filter:brightness(80%) invert(100%) !important;
}

:root[style*="--USER__invertGaiji"] img[class*="gaiji"]{
  -webkit-filter:invert(var(--USER__invertGaiji)) !important;
  filter:invert(var(--USER__invertGaiji)) !important;
}

:root[style*="readium-invertGaiji-on"] img[class*="gaiji"]{
  -webkit-filter:invert(100%) !important;
  filter:invert(100%) !important;
}

:root[style*="readium-normalize-on"]{
  --USER__typeScale:1.2;
}

:root[style*="readium-normalize-on"] p,
:root[style*="readium-normalize-on"] li,
:root[style*="readium-normalize-on"] div,
:root[style*="readium-normalize-on"] pre,
:root[style*="readium-normalize-on"] dd{
  font-size:1rem !important;
}

:root[style*="readium-normalize-on"] h1{
  font-size:1.75rem !important;
  font-size:calc(((1rem * var(--USER__typeScale)) * var(--USER__typeScale)) * var(--USER__typeScale)) !important;
}

:root[style*="readium-normalize-on"] h2{
  font-size:1.5rem !important;
  font-size:calc((1rem * var(--USER__typeScale)) * var(--USER__typeScale)) !important;
}

:root[style*="readium-normalize-on"] h3{
  font-size:1.25rem !important;
  font-size:calc(1rem * var(--USER__typeScale)) !important;
}

:root[style*="readium-normalize-on"] h4,
:root[style*="readium-normalize-on"] h5,
:root[style*="readium-normalize-on"] h6{
  font-size:1rem !important;
}

:root[style*="readium-normalize-on"] small{
  font-size:smaller !important;
}

:root[style*="readium-normalize-on"] sub,
:root[style*="readium-normalize-on"] sup{
  font-size:67.5% !important;
}

:root[style*="readium-normalize-on"][style*="--USER__typeScale"] h1{
  font-size:calc(((1rem * var(--USER__typeScale)) * var(--USER__typeScale)) * var(--USER__typeScale)) !important;
}

:root[style*="readium-normalize-on"][style*="--USER__typeScale"] h2{
  font-size:calc((1rem * var(--USER__typeScale)) * var(--USER__typeScale)) !important;
}

:root[style*="readium-normalize-on"][style*="--USER__typeScale"] h3{
  font-size:calc(1rem * var(--USER__typeScale)) !important;
}

:root[style*="readium-iPadOSPatch-on"] body{
  -webkit-text-size-adjust:none;
}

:root[style*="readium-iPadOSPatch-on"] p, 
:root[style*="readium-iPadOSPatch-on"] h1, 
:root[style*="readium-iPadOSPatch-on"] h2, 
:root[style*="readium-iPadOSPatch-on"] h3, 
:root[style*="readium-iPadOSPatch-on"] h4, 
:root[style*="readium-iPadOSPatch-on"] h5, 
:root[style*="readium-iPadOSPatch-on"] h6, 
:root[style*="readium-iPadOSPatch-on"] li, 
:root[style*="readium-iPadOSPatch-on"] th, 
:root[style*="readium-iPadOSPatch-on"] td, 
:root[style*="readium-iPadOSPatch-on"] dt, 
:root[style*="readium-iPadOSPatch-on"] dd, 
:root[style*="readium-iPadOSPatch-on"] pre, 
:root[style*="readium-iPadOSPatch-on"] address, 
:root[style*="readium-iPadOSPatch-on"] details, 
:root[style*="readium-iPadOSPatch-on"] summary,
:root[style*="readium-iPadOSPatch-on"] figcaption,
:root[style*="readium-iPadOSPatch-on"] div:not(:has(p, h1, h2, h3, h4, h5, h6, li, th, td, dt, dd, pre, address, aside, details, figcaption, summary)),
:root[style*="readium-iPadOSPatch-on"] aside:not(:has(p, h1, h2, h3, h4, h5, h6, li, th, td, dt, dd, pre, address, aside, details, figcaption, summary)){
  -webkit-text-zoom:reset;
}

:root[style*="readium-iPadOSPatch-on"] abbr, 
:root[style*="readium-iPadOSPatch-on"] b, 
:root[style*="readium-iPadOSPatch-on"] bdi, 
:root[style*="readium-iPadOSPatch-on"] bdo, 
:root[style*="readium-iPadOSPatch-on"] cite, 
:root[style*="readium-iPadOSPatch-on"] code, 
:root[style*="readium-iPadOSPatch-on"] dfn, 
:root[style*="readium-iPadOSPatch-on"] em, 
:root[style*="readium-iPadOSPatch-on"] i, 
:root[style*="readium-iPadOSPatch-on"] kbd, 
:root[style*="readium-iPadOSPatch-on"] mark, 
:root[style*="readium-iPadOSPatch-on"] q, 
:root[style*="readium-iPadOSPatch-on"] rp, 
:root[style*="readium-iPadOSPatch-on"] rt, 
:root[style*="readium-iPadOSPatch-on"] ruby, 
:root[style*="readium-iPadOSPatch-on"] s, 
:root[style*="readium-iPadOSPatch-on"] samp, 
:root[style*="readium-iPadOSPatch-on"] small, 
:root[style*="readium-iPadOSPatch-on"] span, 
:root[style*="readium-iPadOSPatch-on"] strong, 
:root[style*="readium-iPadOSPatch-on"] sub, 
:root[style*="readium-iPadOSPatch-on"] sup, 
:root[style*="readium-iPadOSPatch-on"] time, 
:root[style*="readium-iPadOSPatch-on"] u, 
:root[style*="readium-iPadOSPatch-on"] var{
  -webkit-text-zoom:normal;
}

:root[style*="readium-iPadOSPatch-on"] p:not(:has(b, cite, em, i, q, s, small, span, strong)):first-line{
  -webkit-text-zoom:normal;
}`});var ud={};_(ud,{default:()=>Tg});var Tg,md=Ie(()=>{Tg=`/*!
 * Readium CSS v.2.0.5
 * Copyright (c) 2017\u20132026. Readium Foundation. All rights reserved.
 * Use of this source code is governed by a BSD-style license which is detailed in the
 * LICENSE file present in the project repository where this source code is maintained.
 * Core maintainer: Jiminy Panoz <jiminy.panoz@edrlab.org> 
 * Contributors: 
 * Daniel Weck
 * Hadrien Gardeur
 * Innovimax
 * L. Le Meur
 * Mickae\u0308l Menu
 * k_taka
 */

@namespace url("http://www.w3.org/1999/xhtml");

@namespace epub url("http://www.idpf.org/2007/ops");

@namespace m url("http://www.w3.org/1998/Math/MathML");

@namespace svg url("http://www.w3.org/2000/svg");

@-ms-viewport{
  width:device-width;
}

@viewport{
  width:device-width;
  zoom:1;
}

:root{

  --RS__sans-serif-ja-v:'Hiragino Sans', 'Hiragino Kaku Gothic ProN', 'Hiragino Kaku Gothic Pro', '\u30D2\u30E9\u30AE\u30CE\u89D2\u30B4 W3', 'YuGothic', 'Yu Gothic Medium', 'BIZ UDGothic', 'Yu Gothic', '\uFF2D\uFF33\u30B4\u30B7\u30C3\u30AF', 'MS Gothic', sans-serif;

  --RS__serif-ja-v:'Hiragino Mincho ProN', 'Hiragino Mincho Pro', 'YuMincho', 'BIZ UDMincho', 'Yu Mincho', '\uFF2D\uFF33\u660E\u671D', 'MS Mincho', serif;

  --RS__sans-serif-ja:'Hiragino Sans', 'Hiragino Kaku Gothic ProN', 'Hiragino Kaku Gothic Pro', '\u30D2\u30E9\u30AE\u30CE\u89D2\u30B4 W3', 'YuGothic', 'Yu Gothic Medium', 'BIZ UDPGothic', 'Yu Gothic', '\uFF2D\uFF33 \uFF30\u30B4\u30B7\u30C3\u30AF', 'MS PGothic', sans-serif;

  --RS__serif-ja:'Hiragino Mincho ProN', 'Hiragino Mincho Pro', 'YuMincho', 'BIZ UDPMincho', 'Yu Mincho', '\uFF2D\uFF33 \uFF30\u660E\u671D', 'MS PMincho', serif;

  --RS__monospaceTf:ui-monospace, 'Andale Mono', 'Cascadia Code', 'Source Code Pro', Menlo, Consolas, 'DejaVu Sans Mono', monospace;

  --RS__humanistTf:Seravek, Calibri, 'Gill Sans Nova', Roboto, Ubuntu, 'DejaVu Sans', source-sans-pro, sans-serif;

  --RS__sansTf:-ui-sans-serif, -apple-system, system-ui, BlinkMacSystemFont, 'Segoe UI Variable', 'Segoe UI', Inter, Roboto, 'Helvetica Neue', 'Arial Nova', 'Liberation Sans', Arial, sans-serif;

  --RS__modernTf:Athelas, Constantia, Charter, 'Bitstream Charter', Cambria, 'Georgia Pro', Georgia, serif;

  --RS__oldStyleTf:'Iowan Old Style', Sitka, 'Sitka Text', Palatino, 'Book Antiqua', 'URW Palladio L', P052, serif;

  --RS__zh-HK-lineHeightCompensation:1.167;

  --RS__zh-HK-baseFontFamily:'\u65B9\u9AD4', 'PingFang HK', '\u65B9\u9AD4', 'PingFang TC', '\u9ED1\u9AD4', 'Heiti TC', 'Microsoft JhengHei UI', 'Microsoft JhengHei', Roboto, Noto, 'Noto Sans CJK TC', sans-serif;

  --RS__zh-TW-lineHeightCompensation:1.167;

  --RS__zh-TW-baseFontFamily:'\u65B9\u9AD4', 'PingFang TC', '\u9ED1\u9AD4', 'Heiti TC', 'Microsoft JhengHei UI', 'Microsoft JhengHei', Roboto, Noto, 'Noto Sans CJK TC', sans-serif;

  --RS__zh-Hant-lineHeightCompensation:1.167;

  --RS__zh-Hant-baseFontFamily:'\u65B9\u9AD4', 'PingFang TC', '\u9ED1\u9AD4', 'Heiti TC', 'Microsoft JhengHei UI', 'Microsoft JhengHei', Roboto, Noto, 'Noto Sans CJK TC', sans-serif;

  --RS__zh-lineHeightCompensation:1.167;

  --RS__zh-baseFontFamily:'\u65B9\u4F53', 'PingFang SC', '\u9ED1\u4F53', 'Heiti SC', 'Microsoft JhengHei UI', 'Microsoft JhengHei', Roboto, Noto, 'Noto Sans CJK SC', sans-serif;

  --RS__th-lineHeightCompensation:1.067;

  --RS__th-baseFontFamily:Thonburi, 'Leelawadee UI', 'Cordia New', Roboto, Noto, 'Noto Sans Thai', sans-serif;

  --RS__te-baseFontFamily:'Kohinoor Telugu', 'Telugu Sangam MN', 'Nirmala UI', Gautami, Roboto, Noto, 'Noto Sans Telugu', sans-serif;

  --RS__ta-lineHeightCompensation:1.067;

  --RS__ta-baseFontFamily:'Tamil Sangam MN', 'Nirmala UI', Latha, Roboto, Noto, 'Noto Sans Tamil', sans-serif;

  --RS__si-lineHeightCompensation:1.167;

  --RS__si-baseFontFamily:'Sinhala Sangam MN', 'Nirmala UI', 'Iskoola Pota', Roboto, Noto, 'Noto Sans Sinhala', sans-serif;

  --RS__pa-lineHeightCompensation:1.1;

  --RS__pa-baseFontFamily:'Gurmukhi MN', 'Nirmala UI', Kartika, Roboto, Noto, 'Noto Sans Gurmukhi', sans-serif;

  --RS__or-lineHeightCompensation:1.167;

  --RS__or-baseFontFamily:'Oriya Sangam MN', 'Nirmala UI', Kalinga, Roboto, Noto, 'Noto Sans Oriya', sans-serif;

  --RS__ml-lineHeightCompensation:1.067;

  --RS__ml-baseFontFamily:'Malayalam Sangam MN', 'Nirmala UI', Kartika, Roboto, Noto, 'Noto Sans Malayalam', sans-serif;

  --RS__lo-baseFontFamily:'Lao Sangam MN', 'Leelawadee UI', 'Lao UI', Roboto, Noto, 'Noto Sans Lao', sans-serif;

  --RS__ko-lineHeightCompensation:1.167;

  --RS__ko-baseFontFamily:'Nanum Gothic', 'Apple SD Gothic Neo', 'Malgun Gothic', Roboto, Noto, 'Noto Sans CJK KR', sans-serif;

  --RS__kn-lineHeightCompensation:1.1;

  --RS__kn-baseFontFamily:'Kannada Sangam MN', 'Nirmala UI', Tunga, Roboto, Noto, 'Noto Sans Kannada', sans-serif;

  --RS__km-lineHeightCompensation:1.067;

  --RS__km-baseFontFamily:'Khmer Sangam MN', 'Leelawadee UI', 'Khmer UI', Roboto, Noto, 'Noto Sans Khmer', sans-serif;

  --RS__ja-lineHeightCompensation:1.167;

  --RS__ja-baseFontFamily:YuGothic, 'Hiragino Maru Gothic ProN', 'Hiragino Sans', 'Yu Gothic UI', 'Meiryo UI', 'MS Gothic', Roboto, Noto, 'Noto Sans CJK JP', sans-serif;

  --RS__iu-baseFontFamily:'Euphemia UCAS', Euphemia, Roboto, Noto, 'Noto Sans Canadian Aboriginal', sans-serif;

  --RS__hy-baseFontFamily:Mshtakan, Sylfaen, Roboto, Noto, 'Noto Serif Armenian', serif;

  --RS__hi-lineHeightCompensation:1.1;

  --RS__hi-baseFontFamily:'Kohinoor Devanagari', 'Devanagari Sangam MN', Kokila, 'Nirmala UI', Roboto, Noto, 'Noto Sans Devanagari', sans-serif;

  --RS__he-lineHeightCompensation:1.1;

  --RS__he-baseFontFamily:'New Peninim MT', 'Arial Hebrew', Gisha, 'Times New Roman', Roboto, Noto, 'Noto Sans Hebrew', sans-serif;

  --RS__gu-lineHeightCompensation:1.167;

  --RS__gu-baseFontFamily:'Gujarati Sangam MN', 'Nirmala UI', Shruti, Roboto, Noto, 'Noto Sans Gujarati', sans-serif;

  --RS__fa-baseFontFamily:'Geeza Pro', 'Arabic Typesetting', Roboto, Noto, 'Noto Naskh Arabic', 'Times New Roman', serif;

  --RS__chr-lineHeightCompensation:1.167;

  --RS__chr-baseFontFamily:'Plantagenet Cherokee', Roboto, Noto, 'Noto Sans Cherokee';

  --RS__bo-baseFontFamily:Kailasa, 'Microsoft Himalaya', Roboto, Noto, 'Noto Sans Tibetan', sans-serif;

  --RS__bn-lineHeightCompensation:1.067;

  --RS__bn-baseFontFamily:'Kohinoor Bangla', 'Bangla Sangam MN', Vrinda, Roboto, Noto, 'Noto Sans Bengali', sans-serif;

  --RS__ar-baseFontFamily:'Geeza Pro', 'Arabic Typesetting', Roboto, Noto, 'Noto Naskh Arabic', 'Times New Roman', serif;

  --RS__am-lineHeightCompensation:1.167;

  --RS__am-baseFontFamily:Kefa, Nyala, Roboto, Noto, 'Noto Sans Ethiopic', serif;

  --RS__latin-lineHeightCompensation:1;

  --RS__latin-baseFontFamily:var(--RS__oldStyleTf);
  --RS__baseFontFamily:var(--RS__latin-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__latin-lineHeightCompensation);
  --RS__baseLineHeight:calc(1.5 * var(--RS__lineHeightCompensation));

  --RS__selectionTextColor:inherit;

  --RS__selectionBackgroundColor:#b4d8fe;

  --RS__visitedColor:#551A8B;

  --RS__linkColor:#0000EE;

  --RS__textColor:#121212;

  --RS__backgroundColor:#FFFFFF;
  color:var(--RS__textColor) !important;

  background-color:var(--RS__backgroundColor) !important;
}

::-moz-selection{
  color:var(--RS__selectionTextColor);
  background-color:var(--RS__selectionBackgroundColor);
}

::selection{
  color:var(--RS__selectionTextColor);
  background-color:var(--RS__selectionBackgroundColor);
}

html{
  font-family:var(--RS__baseFontFamily);
  line-height:1.6;
  line-height:var(--RS__baseLineHeight);
  text-rendering:optimizelegibility;
}

h1, h2, h3{
  line-height:normal;
}

:lang(ja),
:lang(zh),
:lang(ko){
  word-wrap:break-word;
  -webkit-line-break:strict;
  -epub-line-break:strict;
  line-break:strict;
}

math{
  font-family:"Latin Modern Math", "STIX Two Math", "XITS Math", "STIX Math", "Libertinus Math", "TeX Gyre Termes Math", "TeX Gyre Bonum Math", "TeX Gyre Schola", "DejaVu Math TeX Gyre", "TeX Gyre Pagella Math", "Asana Math", "Cambria Math", "Lucida Bright Math", "Minion Math", STIXGeneral, STIXSizeOneSym, Symbol, "Times New Roman", serif;
}

:lang(am){
  --RS__baseFontFamily:var(--RS__am-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__am-lineHeightCompensation);
}

:lang(ar){
  --RS__baseFontFamily:var(--RS__ar-baseFontFamily);
}

:lang(bn){
  --RS__baseFontFamily:var(--RS__bn-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__bn-lineHeightCompensation);
}

:lang(bo){
  --RS__baseFontFamily:var(--RS__bo-baseFontFamily);
}

:lang(chr){
  --RS__baseFontFamily:var(--RS__chr-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__chr-lineHeightCompensation);
}

:lang(fa){
  --RS__baseFontFamily:var(--RS__fa-baseFontFamily);
}

:lang(gu){
  --RS__baseFontFamily:var(--RS__gu-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__gu-lineHeightCompensation);
}

:lang(he){
  --RS__baseFontFamily:var(--RS__he-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__he-lineHeightCompensation);
}

:lang(hi){
  --RS__baseFontFamily:var(--RS__hi-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__hi-lineHeightCompensation);
}

:lang(hy){
  --RS__baseFontFamily:var(--RS__hy-baseFontFamily);
}

:lang(iu){
  --RS__baseFontFamily:var(--RS__iu-baseFontFamily);
}

:lang(ja){
  --RS__baseFontFamily:var(--RS__ja-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__ja-lineHeightCompensation);
}

:lang(km){
  --RS__baseFontFamily:var(--RS__km-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__km-lineHeightCompensation);
}

:lang(kn){
  --RS__baseFontFamily:var(--RS__kn-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__kn-lineHeightCompensation);
}

:lang(ko){
  --RS__baseFontFamily:var(--RS__ko-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__ko-lineHeightCompensation);
}

:lang(lo){
  --RS__baseFontFamily:var(--RS__lo-baseFontFamily);
}

:lang(ml){
  --RS__baseFontFamily:var(--RS__ml-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__ml-lineHeightCompensation);
}

:lang(or){
  --RS__baseFontFamily:var(--RS__or-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__or-lineHeightCompensation);
}

:lang(pa){
  --RS__baseFontFamily:var(--RS__pa-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__pa-lineHeightCompensation);
}

:lang(si){
  --RS__baseFontFamily:var(--RS__si-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__si-lineHeightCompensation);
}

:lang(ta){
  --RS__baseFontFamily:var(--RS__ta-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__ta-lineHeightCompensation);
}

:lang(te){
  --RS__baseFontFamily:var(--RS__te-baseFontFamily);
}

:lang(th){
  --RS__baseFontFamily:var(--RS__th-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__th-lineHeightCompensation);
}

:lang(zh){
  --RS__baseFontFamily:var(--RS__zh-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__zh-lineHeightCompensation);
}

:lang(zh-Hant){
  --RS__baseFontFamily:var(--RS__zh-Hant-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__zh-Hant-lineHeightCompensation);
}

:lang(zh-TW){
  --RS__baseFontFamily:var(--RS__zh-TW-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__zh-TW-lineHeightCompensation);
}

:lang(zh-HK){
  --RS__baseFontFamily:var(--RS__zh-HK-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__zh-HK-lineHeightCompensation);
}

body{
  widows:2;
  orphans:2;
}

figcaption, th, td{
  widows:1;
  orphans:1;
}

h2, h3, h4, h5, h6, dt,
hr, caption{
  -webkit-column-break-after:avoid;
  page-break-after:avoid;
  break-after:avoid;
}

h1, h2, h3, h4, h5, h6, dt,
figure, tr{
  -webkit-column-break-inside:avoid;
  page-break-inside:avoid;
  break-inside:avoid;
}

body{
  -webkit-hyphenate-character:"\\002D";
  -moz-hyphenate-character:"\\002D";
  -ms-hyphenate-character:"\\002D";
  hyphenate-character:"\\002D";
  -webkit-hyphenate-limit-lines:3;
  -ms-hyphenate-limit-lines:3;
  hyphenate-limit-lines:3;
}

h1, h2, h3, h4, h5, h6, dt,
figcaption, pre, caption, address,
center, code, var{
  -ms-hyphens:none;
  -moz-hyphens:none;
  -webkit-hyphens:none;
  -epub-hyphens:none;
  hyphens:none;
}

body{
  font-variant-numeric:oldstyle-nums proportional-nums;
}

:lang(ja) body,
:lang(zh) body,
:lang(ko) body{
  font-variant-numeric:lining-nums proportional-nums;
}

h1, h2, h3, h4, h5, h6, dt{
  font-variant-numeric:lining-nums proportional-nums;
}

table{
  font-variant-numeric:lining-nums tabular-nums;
}

code, var{
  font-variant-ligatures:none;
  font-variant-numeric:lining-nums tabular-nums slashed-zero;
}

rt{
  font-variant-east-asian:ruby;
}

:lang(ar){
  font-variant-ligatures:common-ligatures;
}

:lang(ko){
  font-kerning:normal;
}

hr{
  color:inherit;
  border-color:currentcolor;
}

table, th, td{
  border-color:currentcolor;
}

figure, blockquote{
  margin:1em 5%;
}

ul, ol{
  padding-left:5%;
}

dd{
  margin-left:5%;
}

pre{
  white-space:pre-wrap;
  -ms-tab-size:2;
  -moz-tab-size:2;
  -webkit-tab-size:2;
  tab-size:2;
}

abbr[title], acronym[title]{
  text-decoration:dotted underline;
}

nobr wbr{
  white-space:normal;
}

ruby > rt, ruby > rp{
  -webkit-user-select:none;
  -moz-user-select:none;
  -ms-user-select:none;
  user-select:none;
}

*:lang(ja):not(:lang(ja-Latn)):not(:lang(ja-Cyrl)),
*:lang(zh):not(:lang(zh-Latn)):not(:lang(zh-Cyrl)),
*:lang(ko):not(:lang(ko-Latn)):not(:lang(ko-Cyrl)),
:lang(ja):not(:lang(ja-Latn)):not(:lang(ja-Cyrl)) cite, 
:lang(ja):not(:lang(ja-Latn)):not(:lang(ja-Cyrl)) dfn, 
:lang(ja):not(:lang(ja-Latn)):not(:lang(ja-Cyrl)) em, 
:lang(ja):not(:lang(ja-Latn)):not(:lang(ja-Cyrl)) i,
:lang(zh):not(:lang(zh-Latn)):not(:lang(zh-Cyrl)) cite, 
:lang(zh):not(:lang(zh-Latn)):not(:lang(zh-Cyrl)) dfn, 
:lang(zh):not(:lang(zh-Latn)):not(:lang(zh-Cyrl)) em, 
:lang(zh):not(:lang(zh-Latn)):not(:lang(zh-Cyrl)) i,
:lang(ko):not(:lang(ko-Latn)):not(:lang(ko-Cyrl)) cite, 
:lang(ko):not(:lang(ko-Latn)):not(:lang(ko-Cyrl)) dfn, 
:lang(ko):not(:lang(ko-Latn)):not(:lang(ko-Cyrl)) em, 
:lang(ko):not(:lang(ko-Latn)):not(:lang(ko-Cyrl)) i{
  font-style:normal;
}

:lang(ja) a,
:lang(zh) a,
:lang(ko) a{
  text-decoration:none;
}

:root{
  --RS__maxMediaWidth:100%;
  --RS__maxMediaHeight:95vh;
  --RS__boxSizingMedia:border-box;
  --RS__boxSizingTable:border-box;
}

a, a span, span a, h1, h2, h3, h4, h5, h6{
  word-wrap:break-word;
}

div{
  max-width:var(--RS__maxMediaWidth);
}

img, svg|svg, video{
  object-fit:contain;

  width:auto;
  height:auto;
  max-width:var(--RS__maxMediaWidth);
  max-height:var(--RS__maxMediaHeight) !important;
  box-sizing:var(--RS__boxSizingMedia);
  -webkit-column-break-inside:avoid;
  page-break-inside:avoid;
  break-inside:avoid;
}

@supports (zoom: 1) and (not ((-webkit-column-axis: horizontal) and (-webkit-column-progression: normal))){

  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] img,
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] svg|svg,
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] video{
    zoom:calc(100% / var(--USER__fontSize));
  }
}

audio{
    max-width:100%;
    -webkit-column-break-inside:avoid;
    page-break-inside:avoid;
    break-inside:avoid;
  }

table{
  max-width:var(--RS__maxMediaWidth);
  box-sizing:var(--RS__boxSizingTable);
}`});var pd={};_(pd,{default:()=>Fg});var Fg,gd=Ie(()=>{Fg=`/*!
 * Readium CSS v.2.0.5
 * Copyright (c) 2017\u20132026. Readium Foundation. All rights reserved.
 * Use of this source code is governed by a BSD-style license which is detailed in the
 * LICENSE file present in the project repository where this source code is maintained.
 * Core maintainer: Jiminy Panoz <jiminy.panoz@edrlab.org> 
 * Contributors: 
 * Daniel Weck
 * Hadrien Gardeur
 * Innovimax
 * L. Le Meur
 * Mickae\u0308l Menu
 * k_taka
 */

@namespace url("http://www.w3.org/1999/xhtml");

@namespace epub url("http://www.idpf.org/2007/ops");

@namespace m url("http://www.w3.org/1998/Math/MathML");

@namespace svg url("http://www.w3.org/2000/svg");

:root{

  --RS__compFontFamily:var(--RS__baseFontFamily);
  --RS__codeFontFamily:var(--RS__monospaceTf);

  --RS__typeScale:1.125;
  --RS__baseFontSize:87.5%;

  --RS__flowSpacing:1.5rem;
  --RS__paraSpacing:0;
  --RS__paraIndent:1em;

  --RS__linkColor:#0000EE;
  --RS__visitedColor:#551A8B;

  --RS__primaryColor:;
  --RS__secondaryColor:;
}

:root:lang(zh){
  --RS__paraIndent:2em;
}

:root{
  quotes:"\\201c" "\\201d" "\\2018" "\\2019";
}

body{
  font-size:var(--RS__baseFontSize);
  text-align:justify;
  text-justify:inter-character;
}

h1, h2, h3, h4, h5, h6{
  font-family:var(--RS__baseFontFamily);
  text-align:left;
  text-align:start;
}

blockquote, figure, p, pre,
aside, footer, form, hr{
  margin-top:var(--RS__flowSpacing);
  margin-bottom:var(--RS__flowSpacing);
}

p{
  margin-top:var(--RS__paraSpacing);
  margin-bottom:var(--RS__paraSpacing);
  text-indent:var(--RS__paraIndent);
}

pre{
  font-family:var(--RS__codeFontFamily);
}

code, kbd, samp, tt{
  font-family:var(--RS__codeFontFamily);
}

sub, sup{
  position:relative;
  font-size:67.5%;
  line-height:1;
}

sub{
  bottom:-0.2ex;
}

sup{
  bottom:0;
}

em{
  -webkit-text-emphasis:dot;
  -epub-text-emphasis:dot;
  text-emphasis:dot;
}

:link{
  color:var(--RS__linkColor);
}

:visited{
  color:var(--RS__visitedColor);
}

h1{
  margin-top:calc(var(--RS__flowSpacing) * 2);
  margin-bottom:calc(var(--RS__flowSpacing) * 2);
  font-size:calc(((1em * var(--RS__typeScale)) * var(--RS__typeScale)) * var(--RS__typeScale));
  text-align:center;
}

h2{
  margin-top:calc(var(--RS__flowSpacing) * 2);
  margin-bottom:var(--RS__flowSpacing);
  font-size:calc((1em * var(--RS__typeScale)) * var(--RS__typeScale));
  text-align:center;
}

h3{
  margin-top:var(--RS__flowSpacing);
  margin-bottom:var(--RS__flowSpacing);
  font-size:calc(1em * var(--RS__typeScale));
  text-align:center;
}

h4{
  margin-top:var(--RS__flowSpacing);
  margin-bottom:var(--RS__flowSpacing);
  font-family:var(--RS__compFontFamily);
  font-size:1em;
}

h5{
  margin-top:var(--RS__flowSpacing);
  margin-bottom:var(--RS__flowSpacing);
  font-family:var(--RS__compFontFamily);
  font-size:smaller;
}

h6{
  margin-top:var(--RS__flowSpacing);
  margin-bottom:0;
  font-family:var(--RS__compFontFamily);
  font-size:smaller;
  font-weight:normal;
}

dl, ol, ul{
  margin-top:var(--RS__flowSpacing);
  margin-bottom:var(--RS__flowSpacing);
}

table{
  margin:var(--RS__flowSpacing) 0;
  border:1px solid currentcolor;
  border-collapse:collapse;
  empty-cells:show;
}

thead, tbody, tfoot, table > tr{
  vertical-align:top;
}

th{
  text-align:left;
}

th, td{
  padding:4px;
  border:1px solid currentcolor;
}`});var fd={};_(fd,{default:()=>zg});var zg,yd=Ie(()=>{zg=`/*!
 * Readium CSS v.2.0.5
 * Copyright (c) 2017\u20132026. Readium Foundation. All rights reserved.
 * Use of this source code is governed by a BSD-style license which is detailed in the
 * LICENSE file present in the project repository where this source code is maintained.
 * Core maintainer: Jiminy Panoz <jiminy.panoz@edrlab.org> 
 * Contributors: 
 * Daniel Weck
 * Hadrien Gardeur
 * Innovimax
 * L. Le Meur
 * Mickae\u0308l Menu
 * k_taka
 */

@namespace url("http://www.w3.org/1999/xhtml");

@namespace epub url("http://www.idpf.org/2007/ops");

@namespace m url("http://www.w3.org/1998/Math/MathML");

@namespace svg url("http://www.w3.org/2000/svg");

:root{

  --RS__viewportWidth:100%;

  --RS__pageGutter:0;

  --RS__defaultLineLength:100%;

  --RS__colGap:0;

  --RS__colCount:1;

  --RS__colWidth:100vw;
}

@page{
  margin:0 !important;
}

:root{
  position:relative;

  -webkit-column-width:var(--RS__colWidth);
  -moz-column-width:var(--RS__colWidth);
  column-width:var(--RS__colWidth);
  -webkit-column-count:var(--RS__colCount);
  -moz-column-count:var(--RS__colCount);
  column-count:var(--RS__colCount);

  -webkit-column-gap:var(--RS__colGap);
  -moz-column-gap:var(--RS__colGap);
  column-gap:var(--RS__colGap);
  -moz-column-fill:auto;
  column-fill:auto;
  width:var(--RS__viewportWidth);
  height:100vh;
  max-width:var(--RS__viewportWidth);
  max-height:100vh;
  min-width:var(--RS__viewportWidth);
  min-height:100vh;
  padding:0 !important;
  margin:0 !important;
  font-size:1rem !important;
  box-sizing:border-box;
  -webkit-touch-callout:none;
}

body{
  width:100%;
  max-width:var(--RS__defaultLineLength) !important;
  margin:0 auto !important;
  box-sizing:border-box;
}

:root:not([style*="readium-scroll-on"]) body{
  padding:0 var(--RS__pageGutter) !important;
}

:root:not([style*="readium-noOverflow-on"]) body{
  overflow:hidden;
}

@supports (overflow: clip){

   :root:not([style*="readium-noOverflow-on"]){
      overflow:clip;
   }

   :root:not([style*="readium-noOverflow-on"]) body{
      overflow:clip;
      overflow-clip-margin:content-box;
   }
}

:root[style*="readium-scroll-on"]{
  -webkit-columns:auto auto !important;
  -moz-columns:auto auto !important;
  columns:auto auto !important;
  width:auto !important;
  height:auto !important;
  max-width:none !important;
  max-height:none !important;
  min-width:0 !important;
  min-height:0 !important;
}

:root[style*="readium-scroll-on"] body{
  max-width:var(--RS__defaultLineLength) !important;
  box-sizing:border-box !important;
}

:root[style*="readium-scroll-on"]:not([style*="readium-noOverflow-on"]) body{
  overflow:auto;
}

@supports (overflow: clip){

  :root[style*="readium-scroll-on"]:not([style*="readium-noOverflow-on"]){
     overflow:auto;
  }

  :root[style*="readium-scroll-on"]:not([style*="readium-noOverflow-on"]) body{
     overflow:clip;
  }
}

:root[style*="readium-scroll-on"][style*="--RS__scrollPaddingTop"] body{
  padding-top:var(--RS__scrollPaddingTop) !important;
}

:root[style*="readium-scroll-on"][style*="--RS__scrollPaddingBottom"] body{
  padding-bottom:var(--RS__scrollPaddingBottom) !important;
}

:root[style*="readium-scroll-on"][style*="--RS__scrollPaddingLeft"] body{
  padding-left:var(--RS__scrollPaddingLeft) !important;
}

:root[style*="readium-scroll-on"][style*="--RS__scrollPaddingRight"] body{
  padding-right:var(--RS__scrollPaddingRight) !important;
}

:root[style*="--USER__backgroundColor"]{
  background-color:var(--USER__backgroundColor) !important;
}

:root[style*="--USER__backgroundColor"] *{
  background-color:transparent !important;
}

:root[style*="--USER__textColor"]{
  color:var(--USER__textColor) !important;
}

:root[style*="--USER__textColor"] *:not(a){
  color:inherit !important;
  background-color:transparent !important;
  border-color:currentcolor !important;
}

:root[style*="--USER__textColor"] svg text{
  fill:currentcolor !important;
  stroke:none !important;
}

:root[style*="--USER__linkColor"] a:link,
:root[style*="--USER__linkColor"] a:link *{
  color:var(--USER__linkColor) !important;
}

:root[style*="--USER__visitedColor"] a:visited,
:root[style*="--USER__visitedColor"] a:visited *{
  color:var(--USER__visitedColor) !important;
}

:root[style*="--USER__selectionBackgroundColor"][style*="--USER__selectionTextColor"] ::-moz-selection{
  color:var(--USER__selectionTextColor) !important;
  background-color:var(--USER__selectionBackgroundColor) !important;
}

:root[style*="--USER__selectionBackgroundColor"][style*="--USER__selectionTextColor"] ::selection{
  color:var(--USER__selectionTextColor) !important;
  background-color:var(--USER__selectionBackgroundColor) !important;
}

:root[style*="--USER__colCount"]{
  -webkit-column-count:var(--USER__colCount);
  -moz-column-count:var(--USER__colCount);
  column-count:var(--USER__colCount);

  --RS__colWidth:auto;
}

:root[style*="--USER__colCount: 0"],
:root[style*="--USER__colCount:0"]{
  -webkit-column-count:1;
  -moz-column-count:1;
  column-count:1;
}

:root[style*="--USER__colCount: 0"],
:root[style*="--USER__colCount:0"],
:root[style*="--USER__colCount: 1"],
:root[style*="--USER__colCount:1"]{
  --RS__colWidth:100vw;
}

:root[style*="--USER__lineLength"] body{
    max-width:var(--USER__lineLength) !important;
  }

:root[style*="--USER__fontFamily"]{
  font-family:var(--USER__fontFamily) !important;
}

:root[style*="--USER__fontFamily"] *{
  font-family:revert !important;
}

:root:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] body{
  zoom:var(--USER__fontSize) !important;
}

:root:not([style*="readium-deprecatedFontSize-on"])[style*="readium-iOSPatch-on"][style*="--USER__fontSize"] body{
  -webkit-text-size-adjust:var(--USER__fontSize) !important;
}

@supports selector(figure:has(> img)){

  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] figure:has(> img),
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] figure:has(> video),
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] figure:has(> svg),
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] figure:has(> canvas),
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] figure:has(> iframe),
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] figure:has(> audio),
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] div:has(> img:only-child),
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] div:has(> video:only-child),
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] div:has(> svg:only-child),
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] div:has(> canvas:only-child),
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] div:has(> iframe:only-child),
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] div:has(> audio:only-child),
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] table{
    zoom:calc(100% / var(--USER__fontSize)) !important;
  }

  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] figcaption,
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] caption,
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] td,
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] th{
    zoom:var(--USER__fontSize) !important;
  }
}

@supports not (zoom: 1){

  :root[style*="--USER__fontSize"]{
    font-size:var(--USER__fontSize) !important;
  }
}

:root[style*="readium-deprecatedFontSize-on"][style*="--USER__fontSize"]{
  font-size:var(--USER__fontSize) !important;
}

:root[style*="--USER__lineHeight"]{
  line-height:var(--USER__lineHeight) !important;
}

:root[style*="--USER__lineHeight"] body,
:root[style*="--USER__lineHeight"] p,
:root[style*="--USER__lineHeight"] li,
:root[style*="--USER__lineHeight"] div{
  line-height:var(--USER__lineHeight) !important;
}

:root[style*="--USER__paraSpacing"] p{
  margin-top:var(--USER__paraSpacing) !important;
  margin-bottom:var(--USER__paraSpacing) !important;
}

:root[style*="--USER__fontWeight"] body{
  font-weight:var(--USER__fontWeight) !important;
}

:root[style*="--USER__fontWeight"] b,
:root[style*="--USER__fontWeight"] strong{
  font-weight:bolder;
}

:root[style*="--USER__fontWidth"] body{
  font-stretch:var(--USER__fontWidth) !important;
}

:root[style*="--USER__fontOpticalSizing"] body{
  font-optical-sizing:var(--USER__fontOpticalSizing) !important;
}

:root[style*="--USER__letterSpacing"] h1,
:root[style*="--USER__letterSpacing"] h2,
:root[style*="--USER__letterSpacing"] h3,
:root[style*="--USER__letterSpacing"] h4,
:root[style*="--USER__letterSpacing"] h5,
:root[style*="--USER__letterSpacing"] h6,
:root[style*="--USER__letterSpacing"] p,
:root[style*="--USER__letterSpacing"] li,
:root[style*="--USER__letterSpacing"] div,
:root[style*="--USER__letterSpacing"] dt,
:root[style*="--USER__letterSpacing"] dd{
  letter-spacing:var(--USER__letterSpacing) !important;
  font-variant:none !important;
}

:root[style*="readium-noRuby-on"] body rt,
:root[style*="readium-noRuby-on"] body rp{
  display:none;
}

:root[style*="readium-blend-on"] svg,
:root[style*="readium-blend-on"] img{
  background-color:transparent !important;
  mix-blend-mode:multiply !important;
}

:root[style*="--USER__darkenImages"] img{
  -webkit-filter:brightness(var(--USER__darkenImages)) !important;
  filter:brightness(var(--USER__darkenImages)) !important;
}

:root[style*="readium-darken-on"] img{
  -webkit-filter:brightness(80%) !important;
  filter:brightness(80%) !important;
}

:root[style*="--USER__invertImages"] img{
  -webkit-filter:invert(var(--USER__invertImages)) !important;
  filter:invert(var(--USER__invertImages)) !important;
}

:root[style*="readium-invert-on"] img{
  -webkit-filter:invert(100%) !important;
  filter:invert(100%) !important;
}

:root[style*="--USER__darkenImages"][style*="--USER__invertImages"] img{
  -webkit-filter:brightness(var(--USER__darkenImages)) invert(var(--USER__invertImages)) !important;
  filter:brightness(var(--USER__darkenImages)) invert(var(--USER__invertImages)) !important;
}

:root[style*="readium-darken-on"][style*="--USER__invertImages"] img{
  -webkit-filter:brightness(80%) invert(var(--USER__invertImages)) !important;
  filter:brightness(80%) invert(var(--USER__invertImages)) !important;
}

:root[style*="--USER__darkenImages"][style*="readium-invert-on"] img{
  -webkit-filter:brightness(var(--USER__darkenImages)) invert(100%) !important;
  filter:brightness(var(--USER__darkenImages)) invert(100%) !important;
}

:root[style*="readium-darken-on"][style*="readium-invert-on"] img{
  -webkit-filter:brightness(80%) invert(100%) !important;
  filter:brightness(80%) invert(100%) !important;
}

:root[style*="--USER__invertGaiji"] img[class*="gaiji"]{
  -webkit-filter:invert(var(--USER__invertGaiji)) !important;
  filter:invert(var(--USER__invertGaiji)) !important;
}

:root[style*="readium-invertGaiji-on"] img[class*="gaiji"]{
  -webkit-filter:invert(100%) !important;
  filter:invert(100%) !important;
}

:root[style*="readium-normalize-on"]{
  --USER__typeScale:1.2;
}

:root[style*="readium-normalize-on"] p,
:root[style*="readium-normalize-on"] li,
:root[style*="readium-normalize-on"] div,
:root[style*="readium-normalize-on"] pre,
:root[style*="readium-normalize-on"] dd{
  font-size:1rem !important;
}

:root[style*="readium-normalize-on"] h1{
  font-size:1.75rem !important;
  font-size:calc(((1rem * var(--USER__typeScale)) * var(--USER__typeScale)) * var(--USER__typeScale)) !important;
}

:root[style*="readium-normalize-on"] h2{
  font-size:1.5rem !important;
  font-size:calc((1rem * var(--USER__typeScale)) * var(--USER__typeScale)) !important;
}

:root[style*="readium-normalize-on"] h3{
  font-size:1.25rem !important;
  font-size:calc(1rem * var(--USER__typeScale)) !important;
}

:root[style*="readium-normalize-on"] h4,
:root[style*="readium-normalize-on"] h5,
:root[style*="readium-normalize-on"] h6{
  font-size:1rem !important;
}

:root[style*="readium-normalize-on"] small{
  font-size:smaller !important;
}

:root[style*="readium-normalize-on"] sub,
:root[style*="readium-normalize-on"] sup{
  font-size:67.5% !important;
}

:root[style*="readium-normalize-on"][style*="--USER__typeScale"] h1{
  font-size:calc(((1rem * var(--USER__typeScale)) * var(--USER__typeScale)) * var(--USER__typeScale)) !important;
}

:root[style*="readium-normalize-on"][style*="--USER__typeScale"] h2{
  font-size:calc((1rem * var(--USER__typeScale)) * var(--USER__typeScale)) !important;
}

:root[style*="readium-normalize-on"][style*="--USER__typeScale"] h3{
  font-size:calc(1rem * var(--USER__typeScale)) !important;
}

:root[style*="readium-iPadOSPatch-on"] body{
  -webkit-text-size-adjust:none;
}

:root[style*="readium-iPadOSPatch-on"] p, 
:root[style*="readium-iPadOSPatch-on"] h1, 
:root[style*="readium-iPadOSPatch-on"] h2, 
:root[style*="readium-iPadOSPatch-on"] h3, 
:root[style*="readium-iPadOSPatch-on"] h4, 
:root[style*="readium-iPadOSPatch-on"] h5, 
:root[style*="readium-iPadOSPatch-on"] h6, 
:root[style*="readium-iPadOSPatch-on"] li, 
:root[style*="readium-iPadOSPatch-on"] th, 
:root[style*="readium-iPadOSPatch-on"] td, 
:root[style*="readium-iPadOSPatch-on"] dt, 
:root[style*="readium-iPadOSPatch-on"] dd, 
:root[style*="readium-iPadOSPatch-on"] pre, 
:root[style*="readium-iPadOSPatch-on"] address, 
:root[style*="readium-iPadOSPatch-on"] details, 
:root[style*="readium-iPadOSPatch-on"] summary,
:root[style*="readium-iPadOSPatch-on"] figcaption,
:root[style*="readium-iPadOSPatch-on"] div:not(:has(p, h1, h2, h3, h4, h5, h6, li, th, td, dt, dd, pre, address, aside, details, figcaption, summary)),
:root[style*="readium-iPadOSPatch-on"] aside:not(:has(p, h1, h2, h3, h4, h5, h6, li, th, td, dt, dd, pre, address, aside, details, figcaption, summary)){
  -webkit-text-zoom:reset;
}

:root[style*="readium-iPadOSPatch-on"] abbr, 
:root[style*="readium-iPadOSPatch-on"] b, 
:root[style*="readium-iPadOSPatch-on"] bdi, 
:root[style*="readium-iPadOSPatch-on"] bdo, 
:root[style*="readium-iPadOSPatch-on"] cite, 
:root[style*="readium-iPadOSPatch-on"] code, 
:root[style*="readium-iPadOSPatch-on"] dfn, 
:root[style*="readium-iPadOSPatch-on"] em, 
:root[style*="readium-iPadOSPatch-on"] i, 
:root[style*="readium-iPadOSPatch-on"] kbd, 
:root[style*="readium-iPadOSPatch-on"] mark, 
:root[style*="readium-iPadOSPatch-on"] q, 
:root[style*="readium-iPadOSPatch-on"] rp, 
:root[style*="readium-iPadOSPatch-on"] rt, 
:root[style*="readium-iPadOSPatch-on"] ruby, 
:root[style*="readium-iPadOSPatch-on"] s, 
:root[style*="readium-iPadOSPatch-on"] samp, 
:root[style*="readium-iPadOSPatch-on"] small, 
:root[style*="readium-iPadOSPatch-on"] span, 
:root[style*="readium-iPadOSPatch-on"] strong, 
:root[style*="readium-iPadOSPatch-on"] sub, 
:root[style*="readium-iPadOSPatch-on"] sup, 
:root[style*="readium-iPadOSPatch-on"] time, 
:root[style*="readium-iPadOSPatch-on"] u, 
:root[style*="readium-iPadOSPatch-on"] var{
  -webkit-text-zoom:normal;
}

:root[style*="readium-iPadOSPatch-on"] p:not(:has(b, cite, em, i, q, s, small, span, strong)):first-line{
  -webkit-text-zoom:normal;
}`});var Sd={};_(Sd,{default:()=>Lg});var Lg,bd=Ie(()=>{Lg=`/*!
 * Readium CSS v.2.0.5
 * Copyright (c) 2017\u20132026. Readium Foundation. All rights reserved.
 * Use of this source code is governed by a BSD-style license which is detailed in the
 * LICENSE file present in the project repository where this source code is maintained.
 * Core maintainer: Jiminy Panoz <jiminy.panoz@edrlab.org> 
 * Contributors: 
 * Daniel Weck
 * Hadrien Gardeur
 * Innovimax
 * L. Le Meur
 * Mickae\u0308l Menu
 * k_taka
 */

@namespace url("http://www.w3.org/1999/xhtml");

@namespace epub url("http://www.idpf.org/2007/ops");

@namespace m url("http://www.w3.org/1998/Math/MathML");

@namespace svg url("http://www.w3.org/2000/svg");

@-ms-viewport{
  width:device-width;
}

@viewport{
  width:device-width;
  zoom:1;
}

:root{

  --RS__sans-serif-ja-v:'Hiragino Sans', 'Hiragino Kaku Gothic ProN', 'Hiragino Kaku Gothic Pro', '\u30D2\u30E9\u30AE\u30CE\u89D2\u30B4 W3', 'YuGothic', 'Yu Gothic Medium', 'BIZ UDGothic', 'Yu Gothic', '\uFF2D\uFF33\u30B4\u30B7\u30C3\u30AF', 'MS Gothic', sans-serif;

  --RS__serif-ja-v:'Hiragino Mincho ProN', 'Hiragino Mincho Pro', 'YuMincho', 'BIZ UDMincho', 'Yu Mincho', '\uFF2D\uFF33\u660E\u671D', 'MS Mincho', serif;

  --RS__sans-serif-ja:'Hiragino Sans', 'Hiragino Kaku Gothic ProN', 'Hiragino Kaku Gothic Pro', '\u30D2\u30E9\u30AE\u30CE\u89D2\u30B4 W3', 'YuGothic', 'Yu Gothic Medium', 'BIZ UDPGothic', 'Yu Gothic', '\uFF2D\uFF33 \uFF30\u30B4\u30B7\u30C3\u30AF', 'MS PGothic', sans-serif;

  --RS__serif-ja:'Hiragino Mincho ProN', 'Hiragino Mincho Pro', 'YuMincho', 'BIZ UDPMincho', 'Yu Mincho', '\uFF2D\uFF33 \uFF30\u660E\u671D', 'MS PMincho', serif;

  --RS__monospaceTf:ui-monospace, 'Andale Mono', 'Cascadia Code', 'Source Code Pro', Menlo, Consolas, 'DejaVu Sans Mono', monospace;

  --RS__humanistTf:Seravek, Calibri, 'Gill Sans Nova', Roboto, Ubuntu, 'DejaVu Sans', source-sans-pro, sans-serif;

  --RS__sansTf:-ui-sans-serif, -apple-system, system-ui, BlinkMacSystemFont, 'Segoe UI Variable', 'Segoe UI', Inter, Roboto, 'Helvetica Neue', 'Arial Nova', 'Liberation Sans', Arial, sans-serif;

  --RS__modernTf:Athelas, Constantia, Charter, 'Bitstream Charter', Cambria, 'Georgia Pro', Georgia, serif;

  --RS__oldStyleTf:'Iowan Old Style', Sitka, 'Sitka Text', Palatino, 'Book Antiqua', 'URW Palladio L', P052, serif;

  --RS__zh-HK-lineHeightCompensation:1.167;

  --RS__zh-HK-baseFontFamily:'\u65B9\u9AD4', 'PingFang HK', '\u65B9\u9AD4', 'PingFang TC', '\u9ED1\u9AD4', 'Heiti TC', 'Microsoft JhengHei UI', 'Microsoft JhengHei', Roboto, Noto, 'Noto Sans CJK TC', sans-serif;

  --RS__zh-TW-lineHeightCompensation:1.167;

  --RS__zh-TW-baseFontFamily:'\u65B9\u9AD4', 'PingFang TC', '\u9ED1\u9AD4', 'Heiti TC', 'Microsoft JhengHei UI', 'Microsoft JhengHei', Roboto, Noto, 'Noto Sans CJK TC', sans-serif;

  --RS__zh-Hant-lineHeightCompensation:1.167;

  --RS__zh-Hant-baseFontFamily:'\u65B9\u9AD4', 'PingFang TC', '\u9ED1\u9AD4', 'Heiti TC', 'Microsoft JhengHei UI', 'Microsoft JhengHei', Roboto, Noto, 'Noto Sans CJK TC', sans-serif;

  --RS__zh-lineHeightCompensation:1.167;

  --RS__zh-baseFontFamily:'\u65B9\u4F53', 'PingFang SC', '\u9ED1\u4F53', 'Heiti SC', 'Microsoft JhengHei UI', 'Microsoft JhengHei', Roboto, Noto, 'Noto Sans CJK SC', sans-serif;

  --RS__th-lineHeightCompensation:1.067;

  --RS__th-baseFontFamily:Thonburi, 'Leelawadee UI', 'Cordia New', Roboto, Noto, 'Noto Sans Thai', sans-serif;

  --RS__te-baseFontFamily:'Kohinoor Telugu', 'Telugu Sangam MN', 'Nirmala UI', Gautami, Roboto, Noto, 'Noto Sans Telugu', sans-serif;

  --RS__ta-lineHeightCompensation:1.067;

  --RS__ta-baseFontFamily:'Tamil Sangam MN', 'Nirmala UI', Latha, Roboto, Noto, 'Noto Sans Tamil', sans-serif;

  --RS__si-lineHeightCompensation:1.167;

  --RS__si-baseFontFamily:'Sinhala Sangam MN', 'Nirmala UI', 'Iskoola Pota', Roboto, Noto, 'Noto Sans Sinhala', sans-serif;

  --RS__pa-lineHeightCompensation:1.1;

  --RS__pa-baseFontFamily:'Gurmukhi MN', 'Nirmala UI', Kartika, Roboto, Noto, 'Noto Sans Gurmukhi', sans-serif;

  --RS__or-lineHeightCompensation:1.167;

  --RS__or-baseFontFamily:'Oriya Sangam MN', 'Nirmala UI', Kalinga, Roboto, Noto, 'Noto Sans Oriya', sans-serif;

  --RS__ml-lineHeightCompensation:1.067;

  --RS__ml-baseFontFamily:'Malayalam Sangam MN', 'Nirmala UI', Kartika, Roboto, Noto, 'Noto Sans Malayalam', sans-serif;

  --RS__lo-baseFontFamily:'Lao Sangam MN', 'Leelawadee UI', 'Lao UI', Roboto, Noto, 'Noto Sans Lao', sans-serif;

  --RS__ko-lineHeightCompensation:1.167;

  --RS__ko-baseFontFamily:'Nanum Gothic', 'Apple SD Gothic Neo', 'Malgun Gothic', Roboto, Noto, 'Noto Sans CJK KR', sans-serif;

  --RS__kn-lineHeightCompensation:1.1;

  --RS__kn-baseFontFamily:'Kannada Sangam MN', 'Nirmala UI', Tunga, Roboto, Noto, 'Noto Sans Kannada', sans-serif;

  --RS__km-lineHeightCompensation:1.067;

  --RS__km-baseFontFamily:'Khmer Sangam MN', 'Leelawadee UI', 'Khmer UI', Roboto, Noto, 'Noto Sans Khmer', sans-serif;

  --RS__ja-lineHeightCompensation:1.167;

  --RS__ja-baseFontFamily:YuGothic, 'Hiragino Maru Gothic ProN', 'Hiragino Sans', 'Yu Gothic UI', 'Meiryo UI', 'MS Gothic', Roboto, Noto, 'Noto Sans CJK JP', sans-serif;

  --RS__iu-baseFontFamily:'Euphemia UCAS', Euphemia, Roboto, Noto, 'Noto Sans Canadian Aboriginal', sans-serif;

  --RS__hy-baseFontFamily:Mshtakan, Sylfaen, Roboto, Noto, 'Noto Serif Armenian', serif;

  --RS__hi-lineHeightCompensation:1.1;

  --RS__hi-baseFontFamily:'Kohinoor Devanagari', 'Devanagari Sangam MN', Kokila, 'Nirmala UI', Roboto, Noto, 'Noto Sans Devanagari', sans-serif;

  --RS__he-lineHeightCompensation:1.1;

  --RS__he-baseFontFamily:'New Peninim MT', 'Arial Hebrew', Gisha, 'Times New Roman', Roboto, Noto, 'Noto Sans Hebrew', sans-serif;

  --RS__gu-lineHeightCompensation:1.167;

  --RS__gu-baseFontFamily:'Gujarati Sangam MN', 'Nirmala UI', Shruti, Roboto, Noto, 'Noto Sans Gujarati', sans-serif;

  --RS__fa-baseFontFamily:'Geeza Pro', 'Arabic Typesetting', Roboto, Noto, 'Noto Naskh Arabic', 'Times New Roman', serif;

  --RS__chr-lineHeightCompensation:1.167;

  --RS__chr-baseFontFamily:'Plantagenet Cherokee', Roboto, Noto, 'Noto Sans Cherokee';

  --RS__bo-baseFontFamily:Kailasa, 'Microsoft Himalaya', Roboto, Noto, 'Noto Sans Tibetan', sans-serif;

  --RS__bn-lineHeightCompensation:1.067;

  --RS__bn-baseFontFamily:'Kohinoor Bangla', 'Bangla Sangam MN', Vrinda, Roboto, Noto, 'Noto Sans Bengali', sans-serif;

  --RS__ar-baseFontFamily:'Geeza Pro', 'Arabic Typesetting', Roboto, Noto, 'Noto Naskh Arabic', 'Times New Roman', serif;

  --RS__am-lineHeightCompensation:1.167;

  --RS__am-baseFontFamily:Kefa, Nyala, Roboto, Noto, 'Noto Sans Ethiopic', serif;

  --RS__latin-lineHeightCompensation:1;

  --RS__latin-baseFontFamily:var(--RS__oldStyleTf);
  --RS__baseFontFamily:var(--RS__latin-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__latin-lineHeightCompensation);
  --RS__baseLineHeight:calc(1.5 * var(--RS__lineHeightCompensation));

  --RS__selectionTextColor:inherit;

  --RS__selectionBackgroundColor:#b4d8fe;

  --RS__visitedColor:#551A8B;

  --RS__linkColor:#0000EE;

  --RS__textColor:#121212;

  --RS__backgroundColor:#FFFFFF;
  color:var(--RS__textColor) !important;

  background-color:var(--RS__backgroundColor) !important;
}

::-moz-selection{
  color:var(--RS__selectionTextColor);
  background-color:var(--RS__selectionBackgroundColor);
}

::selection{
  color:var(--RS__selectionTextColor);
  background-color:var(--RS__selectionBackgroundColor);
}

html{
  font-family:var(--RS__baseFontFamily);
  line-height:1.6;
  line-height:var(--RS__baseLineHeight);
  text-rendering:optimizelegibility;
}

h1, h2, h3{
  line-height:normal;
}

:lang(ja),
:lang(zh),
:lang(ko){
  word-wrap:break-word;
  -webkit-line-break:strict;
  -epub-line-break:strict;
  line-break:strict;
}

math{
  font-family:"Latin Modern Math", "STIX Two Math", "XITS Math", "STIX Math", "Libertinus Math", "TeX Gyre Termes Math", "TeX Gyre Bonum Math", "TeX Gyre Schola", "DejaVu Math TeX Gyre", "TeX Gyre Pagella Math", "Asana Math", "Cambria Math", "Lucida Bright Math", "Minion Math", STIXGeneral, STIXSizeOneSym, Symbol, "Times New Roman", serif;
}

:lang(am){
  --RS__baseFontFamily:var(--RS__am-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__am-lineHeightCompensation);
}

:lang(ar){
  --RS__baseFontFamily:var(--RS__ar-baseFontFamily);
}

:lang(bn){
  --RS__baseFontFamily:var(--RS__bn-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__bn-lineHeightCompensation);
}

:lang(bo){
  --RS__baseFontFamily:var(--RS__bo-baseFontFamily);
}

:lang(chr){
  --RS__baseFontFamily:var(--RS__chr-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__chr-lineHeightCompensation);
}

:lang(fa){
  --RS__baseFontFamily:var(--RS__fa-baseFontFamily);
}

:lang(gu){
  --RS__baseFontFamily:var(--RS__gu-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__gu-lineHeightCompensation);
}

:lang(he){
  --RS__baseFontFamily:var(--RS__he-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__he-lineHeightCompensation);
}

:lang(hi){
  --RS__baseFontFamily:var(--RS__hi-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__hi-lineHeightCompensation);
}

:lang(hy){
  --RS__baseFontFamily:var(--RS__hy-baseFontFamily);
}

:lang(iu){
  --RS__baseFontFamily:var(--RS__iu-baseFontFamily);
}

:lang(ja){
  --RS__baseFontFamily:var(--RS__ja-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__ja-lineHeightCompensation);
}

:lang(km){
  --RS__baseFontFamily:var(--RS__km-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__km-lineHeightCompensation);
}

:lang(kn){
  --RS__baseFontFamily:var(--RS__kn-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__kn-lineHeightCompensation);
}

:lang(ko){
  --RS__baseFontFamily:var(--RS__ko-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__ko-lineHeightCompensation);
}

:lang(lo){
  --RS__baseFontFamily:var(--RS__lo-baseFontFamily);
}

:lang(ml){
  --RS__baseFontFamily:var(--RS__ml-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__ml-lineHeightCompensation);
}

:lang(or){
  --RS__baseFontFamily:var(--RS__or-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__or-lineHeightCompensation);
}

:lang(pa){
  --RS__baseFontFamily:var(--RS__pa-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__pa-lineHeightCompensation);
}

:lang(si){
  --RS__baseFontFamily:var(--RS__si-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__si-lineHeightCompensation);
}

:lang(ta){
  --RS__baseFontFamily:var(--RS__ta-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__ta-lineHeightCompensation);
}

:lang(te){
  --RS__baseFontFamily:var(--RS__te-baseFontFamily);
}

:lang(th){
  --RS__baseFontFamily:var(--RS__th-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__th-lineHeightCompensation);
}

:lang(zh){
  --RS__baseFontFamily:var(--RS__zh-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__zh-lineHeightCompensation);
}

:lang(zh-Hant){
  --RS__baseFontFamily:var(--RS__zh-Hant-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__zh-Hant-lineHeightCompensation);
}

:lang(zh-TW){
  --RS__baseFontFamily:var(--RS__zh-TW-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__zh-TW-lineHeightCompensation);
}

:lang(zh-HK){
  --RS__baseFontFamily:var(--RS__zh-HK-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__zh-HK-lineHeightCompensation);
}

body{
  widows:2;
  orphans:2;
}

figcaption, th, td{
  widows:1;
  orphans:1;
}

h2, h3, h4, h5, h6, dt,
hr, caption{
  -webkit-column-break-after:avoid;
  page-break-after:avoid;
  break-after:avoid;
}

h1, h2, h3, h4, h5, h6, dt,
figure, tr{
  -webkit-column-break-inside:avoid;
  page-break-inside:avoid;
  break-inside:avoid;
}

body{
  -webkit-hyphenate-character:"\\002D";
  -moz-hyphenate-character:"\\002D";
  -ms-hyphenate-character:"\\002D";
  hyphenate-character:"\\002D";
  -webkit-hyphenate-limit-lines:3;
  -ms-hyphenate-limit-lines:3;
  hyphenate-limit-lines:3;
}

h1, h2, h3, h4, h5, h6, dt,
figcaption, pre, caption, address,
center, code, var{
  -ms-hyphens:none;
  -moz-hyphens:none;
  -webkit-hyphens:none;
  -epub-hyphens:none;
  hyphens:none;
}

body{
  font-variant-numeric:oldstyle-nums proportional-nums;
}

:lang(ja) body,
:lang(zh) body,
:lang(ko) body{
  font-variant-numeric:lining-nums proportional-nums;
}

h1, h2, h3, h4, h5, h6, dt{
  font-variant-numeric:lining-nums proportional-nums;
}

table{
  font-variant-numeric:lining-nums tabular-nums;
}

code, var{
  font-variant-ligatures:none;
  font-variant-numeric:lining-nums tabular-nums slashed-zero;
}

rt{
  font-variant-east-asian:ruby;
}

:lang(ar){
  font-variant-ligatures:common-ligatures;
}

:lang(ko){
  font-kerning:normal;
}

hr{
  color:inherit;
  border-color:currentcolor;
}

table, th, td{
  border-color:currentcolor;
}

figure, blockquote{
  margin:1em 5%;
}

ul, ol{
  padding-left:5%;
}

dd{
  margin-left:5%;
}

pre{
  white-space:pre-wrap;
  -ms-tab-size:2;
  -moz-tab-size:2;
  -webkit-tab-size:2;
  tab-size:2;
}

abbr[title], acronym[title]{
  text-decoration:dotted underline;
}

nobr wbr{
  white-space:normal;
}

ruby > rt, ruby > rp{
  -webkit-user-select:none;
  -moz-user-select:none;
  -ms-user-select:none;
  user-select:none;
}

*:lang(ja):not(:lang(ja-Latn)):not(:lang(ja-Cyrl)),
*:lang(zh):not(:lang(zh-Latn)):not(:lang(zh-Cyrl)),
*:lang(ko):not(:lang(ko-Latn)):not(:lang(ko-Cyrl)),
:lang(ja):not(:lang(ja-Latn)):not(:lang(ja-Cyrl)) cite, 
:lang(ja):not(:lang(ja-Latn)):not(:lang(ja-Cyrl)) dfn, 
:lang(ja):not(:lang(ja-Latn)):not(:lang(ja-Cyrl)) em, 
:lang(ja):not(:lang(ja-Latn)):not(:lang(ja-Cyrl)) i,
:lang(zh):not(:lang(zh-Latn)):not(:lang(zh-Cyrl)) cite, 
:lang(zh):not(:lang(zh-Latn)):not(:lang(zh-Cyrl)) dfn, 
:lang(zh):not(:lang(zh-Latn)):not(:lang(zh-Cyrl)) em, 
:lang(zh):not(:lang(zh-Latn)):not(:lang(zh-Cyrl)) i,
:lang(ko):not(:lang(ko-Latn)):not(:lang(ko-Cyrl)) cite, 
:lang(ko):not(:lang(ko-Latn)):not(:lang(ko-Cyrl)) dfn, 
:lang(ko):not(:lang(ko-Latn)):not(:lang(ko-Cyrl)) em, 
:lang(ko):not(:lang(ko-Latn)):not(:lang(ko-Cyrl)) i{
  font-style:normal;
}

:lang(ja) a,
:lang(zh) a,
:lang(ko) a{
  text-decoration:none;
}

:root{
  --RS__maxMediaWidth:100%;
  --RS__maxMediaHeight:100vw;
  --RS__boxSizingMedia:border-box;
  --RS__boxSizingTable:border-box;
}

a, a span, span a, h1, h2, h3, h4, h5, h6{
  word-wrap:break-word;
}

div{
  max-width:var(--RS__maxMediaHeight);
}

img, svg|svg, video{
  object-fit:contain;

  width:auto;
  height:auto;
  max-width:var(--RS__maxMediaHeight);
  max-height:var(--RS__maxMediaWidth) !important;
  box-sizing:var(--RS__boxSizingMedia);
  -webkit-column-break-inside:avoid;
  page-break-inside:avoid;
  break-inside:avoid;
}

@supports (zoom: 1) and (not ((-webkit-column-axis: horizontal) and (-webkit-column-progression: normal))){

  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] img,
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] svg|svg,
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] video,
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] div{
    zoom:calc(100% / var(--USER__fontSize));
  }
}

audio{
  max-width:100%;
  -webkit-column-break-inside:avoid;
  page-break-inside:avoid;
  break-inside:avoid;
}

table{
  max-height:var(--RS__maxMediaWidth);
  box-sizing:var(--RS__boxSizingTable);
}`});var _d={};_(_d,{default:()=>Og});var Og,vd=Ie(()=>{Og=`/*!
 * Readium CSS v.2.0.5
 * Copyright (c) 2017\u20132026. Readium Foundation. All rights reserved.
 * Use of this source code is governed by a BSD-style license which is detailed in the
 * LICENSE file present in the project repository where this source code is maintained.
 * Core maintainer: Jiminy Panoz <jiminy.panoz@edrlab.org> 
 * Contributors: 
 * Daniel Weck
 * Hadrien Gardeur
 * Innovimax
 * L. Le Meur
 * Mickae\u0308l Menu
 * k_taka
 */

@namespace url("http://www.w3.org/1999/xhtml");

@namespace epub url("http://www.idpf.org/2007/ops");

@namespace m url("http://www.w3.org/1998/Math/MathML");

@namespace svg url("http://www.w3.org/2000/svg");

:root{

  --RS__compFontFamily:var(--RS__baseFontFamily);
  --RS__codeFontFamily:var(--RS__monospaceTf);

  --RS__typeScale:1.125;
  --RS__baseFontSize:87.5%;

  --RS__flowSpacing:1.5rem;
  --RS__paraSpacing:0;
  --RS__paraIndent:1em;

  --RS__linkColor:#0000EE;
  --RS__visitedColor:#551A8B;

  --RS__primaryColor:;
  --RS__secondaryColor:;
}

:root:lang(zh){
  --RS__paraIndent:2em;
}

:lang("mn-Mong"){
  --RS__baseFontSize:100%;
}

body{
  font-size:var(--RS__baseFontSize);
  text-align:justify;
  text-justify:inter-character;
}

h1, h2, h3, h4, h5, h6{
  font-family:var(--RS__baseFontFamily);
  text-align:left;
  text-align:start;
}

blockquote, figure, p, pre,
aside, footer, form, hr{
  margin-right:var(--RS__flowSpacing);
  margin-left:var(--RS__flowSpacing);
}

p{
  margin-right:var(--RS__paraSpacing);
  margin-left:var(--RS__paraSpacing);
  text-indent:var(--RS__paraIndent);
}

pre{
  font-family:var(--RS__codeFontFamily);
}

code, kbd, samp, tt{
  font-family:var(--RS__codeFontFamily);
}

sub, sup{
  position:relative;
  font-size:67.5%;
  line-height:1;
}

sub{
  left:-0.2ex;
}

sup{
  right:0;
}

em{
  -webkit-text-emphasis:sesame;
  -epub-text-emphasis:sesame;
  text-emphasis:sesame;
}

:link{
  color:var(--RS__linkColor);
}

:visited{
  color:var(--RS__visitedColor);
}

h1{
  margin-right:calc(var(--RS__flowSpacing) * 2);
  margin-left:calc(var(--RS__flowSpacing) * 2);
  font-size:calc(((1em * var(--RS__typeScale)) * var(--RS__typeScale)) * var(--RS__typeScale));
  text-indent:2rem;
}

h2{
  margin-right:calc(var(--RS__flowSpacing) * 2);
  margin-left:var(--RS__flowSpacing);
  font-size:calc((1em * var(--RS__typeScale)) * var(--RS__typeScale));
  text-indent:3rem;
}

h3{
  margin-right:var(--RS__flowSpacing);
  margin-left:var(--RS__flowSpacing);
  font-size:calc(1em * var(--RS__typeScale));
  text-indent:4rem;
}

h4{
  margin-right:var(--RS__flowSpacing);
  margin-left:var(--RS__flowSpacing);
  font-family:var(--RS__compFontFamily);
  font-size:1em;
  text-indent:4rem;
}

h5{
  margin-right:var(--RS__flowSpacing);
  margin-left:var(--RS__flowSpacing);
  font-family:var(--RS__compFontFamily);
  font-size:smaller;
  text-indent:4rem;
}

h6{
  margin-right:var(--RS__flowSpacing);
  margin-left:0;
  font-family:var(--RS__compFontFamily);
  font-size:smaller;
  font-weight:normal;
  text-indent:4rem;
}

dl, ol, ul{
  margin-right:var(--RS__flowSpacing);
  margin-left:var(--RS__flowSpacing);
}

table{
  margin:0 var(--RS__flowSpacing);
  border:1px solid currentcolor;
  border-collapse:collapse;
  empty-cells:show;
}

thead, tbody, tfoot, table > tr{
  vertical-align:top;
}

th{
  text-align:left;
}

th, td{
  padding:4px;
  border:1px solid currentcolor;
}`});var wd={};_(wd,{default:()=>Ag});var Ag,xd=Ie(()=>{Ag=`/*!
 * Readium CSS v.2.0.5
 * Copyright (c) 2017\u20132026. Readium Foundation. All rights reserved.
 * Use of this source code is governed by a BSD-style license which is detailed in the
 * LICENSE file present in the project repository where this source code is maintained.
 * Core maintainer: Jiminy Panoz <jiminy.panoz@edrlab.org> 
 * Contributors: 
 * Daniel Weck
 * Hadrien Gardeur
 * Innovimax
 * L. Le Meur
 * Mickae\u0308l Menu
 * k_taka
 */

@namespace url("http://www.w3.org/1999/xhtml");

@namespace epub url("http://www.idpf.org/2007/ops");

@namespace m url("http://www.w3.org/1998/Math/MathML");

@namespace svg url("http://www.w3.org/2000/svg");

:root{

   --RS__viewportWidth:100%;

   --RS__pageGutter:0;

   --RS__defaultLineLength:100%;

   --RS__colGap:0;

   --RS__colCount:1;

   --RS__colWidth:100vw;
}

@page{
  margin:0 !important;
}

:root{
  position:relative;

  -webkit-column-width:var(--RS__colWidth);
  -moz-column-width:var(--RS__colWidth);
  column-width:var(--RS__colWidth);
  -webkit-column-count:var(--RS__colCount);
  -moz-column-count:var(--RS__colCount);
  column-count:var(--RS__colCount);

  -webkit-column-gap:var(--RS__colGap);
  -moz-column-gap:var(--RS__colGap);
  column-gap:var(--RS__colGap);
  -moz-column-fill:auto;
  column-fill:auto;
  width:100%;
  height:100vh;
  max-width:100%;
  max-height:100vh;
  min-width:100%;
  min-height:100vh;
  padding:0 !important;
  margin:0 !important;
  font-size:1rem !important;
  box-sizing:border-box;

  hanging-punctuation:last allow-end;
  -webkit-touch-callout:none;
  -ms-writing-mode:tb-rl;
  -webkit-writing-mode:vertical-rl;
  writing-mode:vertical-rl;
}

:root:lang(mn-Mong){
  -ms-writing-mode:tb;
  -webkit-writing-mode:vertical-lr;
  writing-mode:vertical-lr;
}

body{
  width:100%;
  max-height:var(--RS__defaultLineLength) !important;
  margin:auto 0 !important;
  box-sizing:border-box;
}

:root:not([style*="readium-scroll-on"]) body{
  padding:var(--RS__pageGutter) 0 !important;
}

:root:not([style*="readium-noOverflow-on"]) body{
  overflow:hidden;
}

@supports (overflow: clip){

  :root:not([style*="readium-noOverflow-on"]){
     overflow:clip;
  }

  :root:not([style*="readium-noOverflow-on"]) body{
     overflow:clip;
     overflow-clip-margin:content-box;
  }
}

:root[style*="readium-scroll-on"],
:root[style*="readium-noVerticalPagination-on"]{
  -webkit-columns:auto auto !important;
  -moz-columns:auto auto !important;
  columns:auto auto !important;
  width:auto !important;
  max-width:none !important;
  max-height:100vh !important;
  min-width:0 !important;
}

:root[style*="readium-scroll-on"] body,
:root[style*="readium-noVerticalPagination-on"] body{
  max-width:var(--RS__defaultLineLength) !important;
  box-sizing:border-box !important;
}

@supports (overflow: clip){

  :root[style*="readium-scroll-on"]:not([style*="readium-noOverflow-on"]){
     overflow:auto;
  }

  :root[style*="readium-scroll-on"]:not([style*="readium-noOverflow-on"]) body{
     overflow:clip;
  }
}

:root[style*="readium-scroll-on"][style*="--RS__scrollPaddingTop"] body{
  padding-top:var(--RS__scrollPaddingTop) !important;
}

:root[style*="readium-scroll-on"][style*="--RS__scrollPaddingBottom"] body{
  padding-bottom:var(--RS__scrollPaddingBottom) !important;
}

:root[style*="readium-scroll-on"][style*="--RS__scrollPaddingLeft"] body{
  padding-left:var(--RS__scrollPaddingLeft) !important;
}

:root[style*="readium-scroll-on"][style*="--RS__scrollPaddingRight"] body{
  padding-right:var(--RS__scrollPaddingRight) !important;
}

:root[style*="--USER__backgroundColor"]{
  background-color:var(--USER__backgroundColor) !important;
}

:root[style*="--USER__backgroundColor"] *{
  background-color:transparent !important;
}

:root[style*="--USER__textColor"]{
  color:var(--USER__textColor) !important;
}

:root[style*="--USER__textColor"] *:not(a){
  color:inherit !important;
  background-color:transparent !important;
  border-color:currentcolor !important;
}

:root[style*="--USER__textColor"] svg text{
  fill:currentcolor !important;
  stroke:none !important;
}

:root[style*="--USER__linkColor"] a:link,
:root[style*="--USER__linkColor"] a:link *{
  color:var(--USER__linkColor) !important;
}

:root[style*="--USER__visitedColor"] a:visited,
:root[style*="--USER__visitedColor"] a:visited *{
  color:var(--USER__visitedColor) !important;
}

:root[style*="--USER__selectionBackgroundColor"][style*="--USER__selectionTextColor"] ::-moz-selection{
  color:var(--USER__selectionTextColor) !important;
  background-color:var(--USER__selectionBackgroundColor) !important;
}

:root[style*="--USER__selectionBackgroundColor"][style*="--USER__selectionTextColor"] ::selection{
  color:var(--USER__selectionTextColor) !important;
  background-color:var(--USER__selectionBackgroundColor) !important;
}

:root[style*="--USER__lineLength"] body{
    max-height:var(--USER__lineLength) !important;
  }

:root[style*="--USER__fontFamily"]{
  font-family:var(--USER__fontFamily) !important;
}

:root[style*="--USER__fontFamily"] *{
  font-family:revert !important;
}

:root:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] body{
  zoom:var(--USER__fontSize) !important;
}

:root:not([style*="readium-deprecatedFontSize-on"])[style*="readium-iOSPatch-on"][style*="--USER__fontSize"] body{
  -webkit-text-size-adjust:var(--USER__fontSize) !important;
}

@supports selector(figure:has(> img)){

  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] figure:has(> img),
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] figure:has(> video),
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] figure:has(> svg),
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] figure:has(> canvas),
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] figure:has(> iframe),
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] figure:has(> audio),
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] div:has(> img:only-child),
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] div:has(> video:only-child),
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] div:has(> svg:only-child),
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] div:has(> canvas:only-child),
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] div:has(> iframe:only-child),
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] div:has(> audio:only-child),
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] table{
    zoom:calc(100% / var(--USER__fontSize)) !important;
  }

  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] figcaption,
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] caption,
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] td,
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] th{
    zoom:var(--USER__fontSize) !important;
  }
}

@supports not (zoom: 1){

  :root[style*="--USER__fontSize"]{
    font-size:var(--USER__fontSize) !important;
  }
}

:root[style*="readium-deprecatedFontSize-on"][style*="--USER__fontSize"]{
  font-size:var(--USER__fontSize) !important;
}

:root[style*="--USER__lineHeight"]{
  line-height:var(--USER__lineHeight) !important;
}

:root[style*="--USER__lineHeight"] body,
:root[style*="--USER__lineHeight"] p,
:root[style*="--USER__lineHeight"] li,
:root[style*="--USER__lineHeight"] div{
  line-height:var(--USER__lineHeight) !important;
}

:root[style*="--USER__paraSpacing"] p{
  margin-right:var(--USER__paraSpacing) !important;
  margin-left:var(--USER__paraSpacing) !important;
}

:root[style*="--USER__fontWeight"] body{
  font-weight:var(--USER__fontWeight) !important;
}

:root[style*="--USER__fontWeight"] b,
:root[style*="--USER__fontWeight"] strong{
  font-weight:bolder;
}

:root[style*="--USER__fontWidth"] body{
  font-stretch:var(--USER__fontWidth) !important;
}

:root[style*="--USER__fontOpticalSizing"] body{
  font-optical-sizing:var(--USER__fontOpticalSizing) !important;
}

:root[style*="--USER__letterSpacing"] h1,
:root[style*="--USER__letterSpacing"] h2,
:root[style*="--USER__letterSpacing"] h3,
:root[style*="--USER__letterSpacing"] h4,
:root[style*="--USER__letterSpacing"] h5,
:root[style*="--USER__letterSpacing"] h6,
:root[style*="--USER__letterSpacing"] p,
:root[style*="--USER__letterSpacing"] li,
:root[style*="--USER__letterSpacing"] div,
:root[style*="--USER__letterSpacing"] dt,
:root[style*="--USER__letterSpacing"] dd{
  letter-spacing:var(--USER__letterSpacing) !important;
  font-variant:none !important;
}

:root[style*="readium-noRuby-on"] body rt,
:root[style*="readium-noRuby-on"] body rp{
  display:none;
}

:root[style*="readium-blend-on"] svg,
:root[style*="readium-blend-on"] img{
  background-color:transparent !important;
  mix-blend-mode:multiply !important;
}

:root[style*="--USER__darkenImages"] img{
  -webkit-filter:brightness(var(--USER__darkenImages)) !important;
  filter:brightness(var(--USER__darkenImages)) !important;
}

:root[style*="readium-darken-on"] img{
  -webkit-filter:brightness(80%) !important;
  filter:brightness(80%) !important;
}

:root[style*="--USER__invertImages"] img{
  -webkit-filter:invert(var(--USER__invertImages)) !important;
  filter:invert(var(--USER__invertImages)) !important;
}

:root[style*="readium-invert-on"] img{
  -webkit-filter:invert(100%) !important;
  filter:invert(100%) !important;
}

:root[style*="--USER__darkenImages"][style*="--USER__invertImages"] img{
  -webkit-filter:brightness(var(--USER__darkenImages)) invert(var(--USER__invertImages)) !important;
  filter:brightness(var(--USER__darkenImages)) invert(var(--USER__invertImages)) !important;
}

:root[style*="readium-darken-on"][style*="--USER__invertImages"] img{
  -webkit-filter:brightness(80%) invert(var(--USER__invertImages)) !important;
  filter:brightness(80%) invert(var(--USER__invertImages)) !important;
}

:root[style*="--USER__darkenImages"][style*="readium-invert-on"] img{
  -webkit-filter:brightness(var(--USER__darkenImages)) invert(100%) !important;
  filter:brightness(var(--USER__darkenImages)) invert(100%) !important;
}

:root[style*="readium-darken-on"][style*="readium-invert-on"] img{
  -webkit-filter:brightness(80%) invert(100%) !important;
  filter:brightness(80%) invert(100%) !important;
}

:root[style*="--USER__invertGaiji"] img[class*="gaiji"]{
  -webkit-filter:invert(var(--USER__invertGaiji)) !important;
  filter:invert(var(--USER__invertGaiji)) !important;
}

:root[style*="readium-invertGaiji-on"] img[class*="gaiji"]{
  -webkit-filter:invert(100%) !important;
  filter:invert(100%) !important;
}

:root[style*="readium-normalize-on"]{
  --USER__typeScale:1.2;
}

:root[style*="readium-normalize-on"] p,
:root[style*="readium-normalize-on"] li,
:root[style*="readium-normalize-on"] div,
:root[style*="readium-normalize-on"] pre,
:root[style*="readium-normalize-on"] dd{
  font-size:1rem !important;
}

:root[style*="readium-normalize-on"] h1{
  font-size:1.75rem !important;
  font-size:calc(((1rem * var(--USER__typeScale)) * var(--USER__typeScale)) * var(--USER__typeScale)) !important;
}

:root[style*="readium-normalize-on"] h2{
  font-size:1.5rem !important;
  font-size:calc((1rem * var(--USER__typeScale)) * var(--USER__typeScale)) !important;
}

:root[style*="readium-normalize-on"] h3{
  font-size:1.25rem !important;
  font-size:calc(1rem * var(--USER__typeScale)) !important;
}

:root[style*="readium-normalize-on"] h4,
:root[style*="readium-normalize-on"] h5,
:root[style*="readium-normalize-on"] h6{
  font-size:1rem !important;
}

:root[style*="readium-normalize-on"] small{
  font-size:smaller !important;
}

:root[style*="readium-normalize-on"] sub,
:root[style*="readium-normalize-on"] sup{
  font-size:67.5% !important;
}

:root[style*="readium-normalize-on"][style*="--USER__typeScale"] h1{
  font-size:calc(((1rem * var(--USER__typeScale)) * var(--USER__typeScale)) * var(--USER__typeScale)) !important;
}

:root[style*="readium-normalize-on"][style*="--USER__typeScale"] h2{
  font-size:calc((1rem * var(--USER__typeScale)) * var(--USER__typeScale)) !important;
}

:root[style*="readium-normalize-on"][style*="--USER__typeScale"] h3{
  font-size:calc(1rem * var(--USER__typeScale)) !important;
}

:root[style*="readium-iPadOSPatch-on"] body{
  -webkit-text-size-adjust:none;
}

:root[style*="readium-iPadOSPatch-on"] p, 
:root[style*="readium-iPadOSPatch-on"] h1, 
:root[style*="readium-iPadOSPatch-on"] h2, 
:root[style*="readium-iPadOSPatch-on"] h3, 
:root[style*="readium-iPadOSPatch-on"] h4, 
:root[style*="readium-iPadOSPatch-on"] h5, 
:root[style*="readium-iPadOSPatch-on"] h6, 
:root[style*="readium-iPadOSPatch-on"] li, 
:root[style*="readium-iPadOSPatch-on"] th, 
:root[style*="readium-iPadOSPatch-on"] td, 
:root[style*="readium-iPadOSPatch-on"] dt, 
:root[style*="readium-iPadOSPatch-on"] dd, 
:root[style*="readium-iPadOSPatch-on"] pre, 
:root[style*="readium-iPadOSPatch-on"] address, 
:root[style*="readium-iPadOSPatch-on"] details, 
:root[style*="readium-iPadOSPatch-on"] summary,
:root[style*="readium-iPadOSPatch-on"] figcaption,
:root[style*="readium-iPadOSPatch-on"] div:not(:has(p, h1, h2, h3, h4, h5, h6, li, th, td, dt, dd, pre, address, aside, details, figcaption, summary)),
:root[style*="readium-iPadOSPatch-on"] aside:not(:has(p, h1, h2, h3, h4, h5, h6, li, th, td, dt, dd, pre, address, aside, details, figcaption, summary)){
  -webkit-text-zoom:reset;
}

:root[style*="readium-iPadOSPatch-on"] abbr, 
:root[style*="readium-iPadOSPatch-on"] b, 
:root[style*="readium-iPadOSPatch-on"] bdi, 
:root[style*="readium-iPadOSPatch-on"] bdo, 
:root[style*="readium-iPadOSPatch-on"] cite, 
:root[style*="readium-iPadOSPatch-on"] code, 
:root[style*="readium-iPadOSPatch-on"] dfn, 
:root[style*="readium-iPadOSPatch-on"] em, 
:root[style*="readium-iPadOSPatch-on"] i, 
:root[style*="readium-iPadOSPatch-on"] kbd, 
:root[style*="readium-iPadOSPatch-on"] mark, 
:root[style*="readium-iPadOSPatch-on"] q, 
:root[style*="readium-iPadOSPatch-on"] rp, 
:root[style*="readium-iPadOSPatch-on"] rt, 
:root[style*="readium-iPadOSPatch-on"] ruby, 
:root[style*="readium-iPadOSPatch-on"] s, 
:root[style*="readium-iPadOSPatch-on"] samp, 
:root[style*="readium-iPadOSPatch-on"] small, 
:root[style*="readium-iPadOSPatch-on"] span, 
:root[style*="readium-iPadOSPatch-on"] strong, 
:root[style*="readium-iPadOSPatch-on"] sub, 
:root[style*="readium-iPadOSPatch-on"] sup, 
:root[style*="readium-iPadOSPatch-on"] time, 
:root[style*="readium-iPadOSPatch-on"] u, 
:root[style*="readium-iPadOSPatch-on"] var{
  -webkit-text-zoom:normal;
}

:root[style*="readium-iPadOSPatch-on"] p:not(:has(b, cite, em, i, q, s, small, span, strong)):first-line{
  -webkit-text-zoom:normal;
}`});var kd={};_(kd,{default:()=>Mg});var Mg,Cd=Ie(()=>{Mg=`/*!
 * Readium CSS v.2.0.5
 * Copyright (c) 2017\u20132026. Readium Foundation. All rights reserved.
 * Use of this source code is governed by a BSD-style license which is detailed in the
 * LICENSE file present in the project repository where this source code is maintained.
 * Core maintainer: Jiminy Panoz <jiminy.panoz@edrlab.org> 
 * Contributors: 
 * Daniel Weck
 * Hadrien Gardeur
 * Innovimax
 * L. Le Meur
 * Mickae\u0308l Menu
 * k_taka
 */

@namespace url("http://www.w3.org/1999/xhtml");

@namespace epub url("http://www.idpf.org/2007/ops");

@namespace m url("http://www.w3.org/1998/Math/MathML");

@namespace svg url("http://www.w3.org/2000/svg");

@-ms-viewport{
  width:device-width;
}

@viewport{
  width:device-width;
  zoom:1;
}

:root{

  --RS__sans-serif-ja-v:'Hiragino Sans', 'Hiragino Kaku Gothic ProN', 'Hiragino Kaku Gothic Pro', '\u30D2\u30E9\u30AE\u30CE\u89D2\u30B4 W3', 'YuGothic', 'Yu Gothic Medium', 'BIZ UDGothic', 'Yu Gothic', '\uFF2D\uFF33\u30B4\u30B7\u30C3\u30AF', 'MS Gothic', sans-serif;

  --RS__serif-ja-v:'Hiragino Mincho ProN', 'Hiragino Mincho Pro', 'YuMincho', 'BIZ UDMincho', 'Yu Mincho', '\uFF2D\uFF33\u660E\u671D', 'MS Mincho', serif;

  --RS__sans-serif-ja:'Hiragino Sans', 'Hiragino Kaku Gothic ProN', 'Hiragino Kaku Gothic Pro', '\u30D2\u30E9\u30AE\u30CE\u89D2\u30B4 W3', 'YuGothic', 'Yu Gothic Medium', 'BIZ UDPGothic', 'Yu Gothic', '\uFF2D\uFF33 \uFF30\u30B4\u30B7\u30C3\u30AF', 'MS PGothic', sans-serif;

  --RS__serif-ja:'Hiragino Mincho ProN', 'Hiragino Mincho Pro', 'YuMincho', 'BIZ UDPMincho', 'Yu Mincho', '\uFF2D\uFF33 \uFF30\u660E\u671D', 'MS PMincho', serif;

  --RS__monospaceTf:ui-monospace, 'Andale Mono', 'Cascadia Code', 'Source Code Pro', Menlo, Consolas, 'DejaVu Sans Mono', monospace;

  --RS__humanistTf:Seravek, Calibri, 'Gill Sans Nova', Roboto, Ubuntu, 'DejaVu Sans', source-sans-pro, sans-serif;

  --RS__sansTf:-ui-sans-serif, -apple-system, system-ui, BlinkMacSystemFont, 'Segoe UI Variable', 'Segoe UI', Inter, Roboto, 'Helvetica Neue', 'Arial Nova', 'Liberation Sans', Arial, sans-serif;

  --RS__modernTf:Athelas, Constantia, Charter, 'Bitstream Charter', Cambria, 'Georgia Pro', Georgia, serif;

  --RS__oldStyleTf:'Iowan Old Style', Sitka, 'Sitka Text', Palatino, 'Book Antiqua', 'URW Palladio L', P052, serif;

  --RS__zh-HK-lineHeightCompensation:1.167;

  --RS__zh-HK-baseFontFamily:'\u65B9\u9AD4', 'PingFang HK', '\u65B9\u9AD4', 'PingFang TC', '\u9ED1\u9AD4', 'Heiti TC', 'Microsoft JhengHei UI', 'Microsoft JhengHei', Roboto, Noto, 'Noto Sans CJK TC', sans-serif;

  --RS__zh-TW-lineHeightCompensation:1.167;

  --RS__zh-TW-baseFontFamily:'\u65B9\u9AD4', 'PingFang TC', '\u9ED1\u9AD4', 'Heiti TC', 'Microsoft JhengHei UI', 'Microsoft JhengHei', Roboto, Noto, 'Noto Sans CJK TC', sans-serif;

  --RS__zh-Hant-lineHeightCompensation:1.167;

  --RS__zh-Hant-baseFontFamily:'\u65B9\u9AD4', 'PingFang TC', '\u9ED1\u9AD4', 'Heiti TC', 'Microsoft JhengHei UI', 'Microsoft JhengHei', Roboto, Noto, 'Noto Sans CJK TC', sans-serif;

  --RS__zh-lineHeightCompensation:1.167;

  --RS__zh-baseFontFamily:'\u65B9\u4F53', 'PingFang SC', '\u9ED1\u4F53', 'Heiti SC', 'Microsoft JhengHei UI', 'Microsoft JhengHei', Roboto, Noto, 'Noto Sans CJK SC', sans-serif;

  --RS__th-lineHeightCompensation:1.067;

  --RS__th-baseFontFamily:Thonburi, 'Leelawadee UI', 'Cordia New', Roboto, Noto, 'Noto Sans Thai', sans-serif;

  --RS__te-baseFontFamily:'Kohinoor Telugu', 'Telugu Sangam MN', 'Nirmala UI', Gautami, Roboto, Noto, 'Noto Sans Telugu', sans-serif;

  --RS__ta-lineHeightCompensation:1.067;

  --RS__ta-baseFontFamily:'Tamil Sangam MN', 'Nirmala UI', Latha, Roboto, Noto, 'Noto Sans Tamil', sans-serif;

  --RS__si-lineHeightCompensation:1.167;

  --RS__si-baseFontFamily:'Sinhala Sangam MN', 'Nirmala UI', 'Iskoola Pota', Roboto, Noto, 'Noto Sans Sinhala', sans-serif;

  --RS__pa-lineHeightCompensation:1.1;

  --RS__pa-baseFontFamily:'Gurmukhi MN', 'Nirmala UI', Kartika, Roboto, Noto, 'Noto Sans Gurmukhi', sans-serif;

  --RS__or-lineHeightCompensation:1.167;

  --RS__or-baseFontFamily:'Oriya Sangam MN', 'Nirmala UI', Kalinga, Roboto, Noto, 'Noto Sans Oriya', sans-serif;

  --RS__ml-lineHeightCompensation:1.067;

  --RS__ml-baseFontFamily:'Malayalam Sangam MN', 'Nirmala UI', Kartika, Roboto, Noto, 'Noto Sans Malayalam', sans-serif;

  --RS__lo-baseFontFamily:'Lao Sangam MN', 'Leelawadee UI', 'Lao UI', Roboto, Noto, 'Noto Sans Lao', sans-serif;

  --RS__ko-lineHeightCompensation:1.167;

  --RS__ko-baseFontFamily:'Nanum Gothic', 'Apple SD Gothic Neo', 'Malgun Gothic', Roboto, Noto, 'Noto Sans CJK KR', sans-serif;

  --RS__kn-lineHeightCompensation:1.1;

  --RS__kn-baseFontFamily:'Kannada Sangam MN', 'Nirmala UI', Tunga, Roboto, Noto, 'Noto Sans Kannada', sans-serif;

  --RS__km-lineHeightCompensation:1.067;

  --RS__km-baseFontFamily:'Khmer Sangam MN', 'Leelawadee UI', 'Khmer UI', Roboto, Noto, 'Noto Sans Khmer', sans-serif;

  --RS__ja-lineHeightCompensation:1.167;

  --RS__ja-baseFontFamily:YuGothic, 'Hiragino Maru Gothic ProN', 'Hiragino Sans', 'Yu Gothic UI', 'Meiryo UI', 'MS Gothic', Roboto, Noto, 'Noto Sans CJK JP', sans-serif;

  --RS__iu-baseFontFamily:'Euphemia UCAS', Euphemia, Roboto, Noto, 'Noto Sans Canadian Aboriginal', sans-serif;

  --RS__hy-baseFontFamily:Mshtakan, Sylfaen, Roboto, Noto, 'Noto Serif Armenian', serif;

  --RS__hi-lineHeightCompensation:1.1;

  --RS__hi-baseFontFamily:'Kohinoor Devanagari', 'Devanagari Sangam MN', Kokila, 'Nirmala UI', Roboto, Noto, 'Noto Sans Devanagari', sans-serif;

  --RS__he-lineHeightCompensation:1.1;

  --RS__he-baseFontFamily:'New Peninim MT', 'Arial Hebrew', Gisha, 'Times New Roman', Roboto, Noto, 'Noto Sans Hebrew', sans-serif;

  --RS__gu-lineHeightCompensation:1.167;

  --RS__gu-baseFontFamily:'Gujarati Sangam MN', 'Nirmala UI', Shruti, Roboto, Noto, 'Noto Sans Gujarati', sans-serif;

  --RS__fa-baseFontFamily:'Geeza Pro', 'Arabic Typesetting', Roboto, Noto, 'Noto Naskh Arabic', 'Times New Roman', serif;

  --RS__chr-lineHeightCompensation:1.167;

  --RS__chr-baseFontFamily:'Plantagenet Cherokee', Roboto, Noto, 'Noto Sans Cherokee';

  --RS__bo-baseFontFamily:Kailasa, 'Microsoft Himalaya', Roboto, Noto, 'Noto Sans Tibetan', sans-serif;

  --RS__bn-lineHeightCompensation:1.067;

  --RS__bn-baseFontFamily:'Kohinoor Bangla', 'Bangla Sangam MN', Vrinda, Roboto, Noto, 'Noto Sans Bengali', sans-serif;

  --RS__ar-baseFontFamily:'Geeza Pro', 'Arabic Typesetting', Roboto, Noto, 'Noto Naskh Arabic', 'Times New Roman', serif;

  --RS__am-lineHeightCompensation:1.167;

  --RS__am-baseFontFamily:Kefa, Nyala, Roboto, Noto, 'Noto Sans Ethiopic', serif;

  --RS__latin-lineHeightCompensation:1;

  --RS__latin-baseFontFamily:var(--RS__oldStyleTf);
  --RS__baseFontFamily:var(--RS__latin-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__latin-lineHeightCompensation);
  --RS__baseLineHeight:calc(1.5 * var(--RS__lineHeightCompensation));

  --RS__selectionTextColor:inherit;

  --RS__selectionBackgroundColor:#b4d8fe;

  --RS__visitedColor:#551A8B;

  --RS__linkColor:#0000EE;

  --RS__textColor:#121212;

  --RS__backgroundColor:#FFFFFF;
  color:var(--RS__textColor) !important;

  background-color:var(--RS__backgroundColor) !important;
}

::-moz-selection{
  color:var(--RS__selectionTextColor);
  background-color:var(--RS__selectionBackgroundColor);
}

::selection{
  color:var(--RS__selectionTextColor);
  background-color:var(--RS__selectionBackgroundColor);
}

html{
  font-family:var(--RS__baseFontFamily);
  line-height:1.6;
  line-height:var(--RS__baseLineHeight);
  text-rendering:optimizelegibility;
}

h1, h2, h3{
  line-height:normal;
}

:lang(ja),
:lang(zh),
:lang(ko){
  word-wrap:break-word;
  -webkit-line-break:strict;
  -epub-line-break:strict;
  line-break:strict;
}

math{
  font-family:"Latin Modern Math", "STIX Two Math", "XITS Math", "STIX Math", "Libertinus Math", "TeX Gyre Termes Math", "TeX Gyre Bonum Math", "TeX Gyre Schola", "DejaVu Math TeX Gyre", "TeX Gyre Pagella Math", "Asana Math", "Cambria Math", "Lucida Bright Math", "Minion Math", STIXGeneral, STIXSizeOneSym, Symbol, "Times New Roman", serif;
}

:lang(am){
  --RS__baseFontFamily:var(--RS__am-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__am-lineHeightCompensation);
}

:lang(ar){
  --RS__baseFontFamily:var(--RS__ar-baseFontFamily);
}

:lang(bn){
  --RS__baseFontFamily:var(--RS__bn-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__bn-lineHeightCompensation);
}

:lang(bo){
  --RS__baseFontFamily:var(--RS__bo-baseFontFamily);
}

:lang(chr){
  --RS__baseFontFamily:var(--RS__chr-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__chr-lineHeightCompensation);
}

:lang(fa){
  --RS__baseFontFamily:var(--RS__fa-baseFontFamily);
}

:lang(gu){
  --RS__baseFontFamily:var(--RS__gu-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__gu-lineHeightCompensation);
}

:lang(he){
  --RS__baseFontFamily:var(--RS__he-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__he-lineHeightCompensation);
}

:lang(hi){
  --RS__baseFontFamily:var(--RS__hi-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__hi-lineHeightCompensation);
}

:lang(hy){
  --RS__baseFontFamily:var(--RS__hy-baseFontFamily);
}

:lang(iu){
  --RS__baseFontFamily:var(--RS__iu-baseFontFamily);
}

:lang(ja){
  --RS__baseFontFamily:var(--RS__ja-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__ja-lineHeightCompensation);
}

:lang(km){
  --RS__baseFontFamily:var(--RS__km-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__km-lineHeightCompensation);
}

:lang(kn){
  --RS__baseFontFamily:var(--RS__kn-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__kn-lineHeightCompensation);
}

:lang(ko){
  --RS__baseFontFamily:var(--RS__ko-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__ko-lineHeightCompensation);
}

:lang(lo){
  --RS__baseFontFamily:var(--RS__lo-baseFontFamily);
}

:lang(ml){
  --RS__baseFontFamily:var(--RS__ml-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__ml-lineHeightCompensation);
}

:lang(or){
  --RS__baseFontFamily:var(--RS__or-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__or-lineHeightCompensation);
}

:lang(pa){
  --RS__baseFontFamily:var(--RS__pa-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__pa-lineHeightCompensation);
}

:lang(si){
  --RS__baseFontFamily:var(--RS__si-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__si-lineHeightCompensation);
}

:lang(ta){
  --RS__baseFontFamily:var(--RS__ta-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__ta-lineHeightCompensation);
}

:lang(te){
  --RS__baseFontFamily:var(--RS__te-baseFontFamily);
}

:lang(th){
  --RS__baseFontFamily:var(--RS__th-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__th-lineHeightCompensation);
}

:lang(zh){
  --RS__baseFontFamily:var(--RS__zh-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__zh-lineHeightCompensation);
}

:lang(zh-Hant){
  --RS__baseFontFamily:var(--RS__zh-Hant-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__zh-Hant-lineHeightCompensation);
}

:lang(zh-TW){
  --RS__baseFontFamily:var(--RS__zh-TW-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__zh-TW-lineHeightCompensation);
}

:lang(zh-HK){
  --RS__baseFontFamily:var(--RS__zh-HK-baseFontFamily);
  --RS__lineHeightCompensation:var(--RS__zh-HK-lineHeightCompensation);
}

body{
  widows:2;
  orphans:2;
}

figcaption, th, td{
  widows:1;
  orphans:1;
}

h2, h3, h4, h5, h6, dt,
hr, caption{
  -webkit-column-break-after:avoid;
  page-break-after:avoid;
  break-after:avoid;
}

h1, h2, h3, h4, h5, h6, dt,
figure, tr{
  -webkit-column-break-inside:avoid;
  page-break-inside:avoid;
  break-inside:avoid;
}

body{
  -webkit-hyphenate-character:"\\002D";
  -moz-hyphenate-character:"\\002D";
  -ms-hyphenate-character:"\\002D";
  hyphenate-character:"\\002D";
  -webkit-hyphenate-limit-lines:3;
  -ms-hyphenate-limit-lines:3;
  hyphenate-limit-lines:3;
}

h1, h2, h3, h4, h5, h6, dt,
figcaption, pre, caption, address,
center, code, var{
  -ms-hyphens:none;
  -moz-hyphens:none;
  -webkit-hyphens:none;
  -epub-hyphens:none;
  hyphens:none;
}

body{
  font-variant-numeric:oldstyle-nums proportional-nums;
}

:lang(ja) body,
:lang(zh) body,
:lang(ko) body{
  font-variant-numeric:lining-nums proportional-nums;
}

h1, h2, h3, h4, h5, h6, dt{
  font-variant-numeric:lining-nums proportional-nums;
}

table{
  font-variant-numeric:lining-nums tabular-nums;
}

code, var{
  font-variant-ligatures:none;
  font-variant-numeric:lining-nums tabular-nums slashed-zero;
}

rt{
  font-variant-east-asian:ruby;
}

:lang(ar){
  font-variant-ligatures:common-ligatures;
}

:lang(ko){
  font-kerning:normal;
}

hr{
  color:inherit;
  border-color:currentcolor;
}

table, th, td{
  border-color:currentcolor;
}

figure, blockquote{
  margin:1em 5%;
}

ul, ol{
  padding-left:5%;
}

dd{
  margin-left:5%;
}

pre{
  white-space:pre-wrap;
  -ms-tab-size:2;
  -moz-tab-size:2;
  -webkit-tab-size:2;
  tab-size:2;
}

abbr[title], acronym[title]{
  text-decoration:dotted underline;
}

nobr wbr{
  white-space:normal;
}

ruby > rt, ruby > rp{
  -webkit-user-select:none;
  -moz-user-select:none;
  -ms-user-select:none;
  user-select:none;
}

*:lang(ja):not(:lang(ja-Latn)):not(:lang(ja-Cyrl)),
*:lang(zh):not(:lang(zh-Latn)):not(:lang(zh-Cyrl)),
*:lang(ko):not(:lang(ko-Latn)):not(:lang(ko-Cyrl)),
:lang(ja):not(:lang(ja-Latn)):not(:lang(ja-Cyrl)) cite, 
:lang(ja):not(:lang(ja-Latn)):not(:lang(ja-Cyrl)) dfn, 
:lang(ja):not(:lang(ja-Latn)):not(:lang(ja-Cyrl)) em, 
:lang(ja):not(:lang(ja-Latn)):not(:lang(ja-Cyrl)) i,
:lang(zh):not(:lang(zh-Latn)):not(:lang(zh-Cyrl)) cite, 
:lang(zh):not(:lang(zh-Latn)):not(:lang(zh-Cyrl)) dfn, 
:lang(zh):not(:lang(zh-Latn)):not(:lang(zh-Cyrl)) em, 
:lang(zh):not(:lang(zh-Latn)):not(:lang(zh-Cyrl)) i,
:lang(ko):not(:lang(ko-Latn)):not(:lang(ko-Cyrl)) cite, 
:lang(ko):not(:lang(ko-Latn)):not(:lang(ko-Cyrl)) dfn, 
:lang(ko):not(:lang(ko-Latn)):not(:lang(ko-Cyrl)) em, 
:lang(ko):not(:lang(ko-Latn)):not(:lang(ko-Cyrl)) i{
  font-style:normal;
}

:lang(ja) a,
:lang(zh) a,
:lang(ko) a{
  text-decoration:none;
}

:root{
  --RS__maxMediaWidth:100%;
  --RS__maxMediaHeight:95vh;
  --RS__boxSizingMedia:border-box;
  --RS__boxSizingTable:border-box;
}

a, a span, span a, h1, h2, h3, h4, h5, h6{
  word-wrap:break-word;
}

div{
  max-width:var(--RS__maxMediaWidth);
}

img, svg|svg, video{
  object-fit:contain;

  width:auto;
  height:auto;
  max-width:var(--RS__maxMediaWidth);
  max-height:var(--RS__maxMediaHeight) !important;
  box-sizing:var(--RS__boxSizingMedia);
  -webkit-column-break-inside:avoid;
  page-break-inside:avoid;
  break-inside:avoid;
}

@supports (zoom: 1) and (not ((-webkit-column-axis: horizontal) and (-webkit-column-progression: normal))){

  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] img,
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] svg|svg,
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] video{
    zoom:calc(100% / var(--USER__fontSize));
  }
}

audio{
    max-width:100%;
    -webkit-column-break-inside:avoid;
    page-break-inside:avoid;
    break-inside:avoid;
  }

table{
  max-width:var(--RS__maxMediaWidth);
  box-sizing:var(--RS__boxSizingTable);
}`});var Rd={};_(Rd,{default:()=>Ng});var Ng,Pd=Ie(()=>{Ng=`/*!
 * Readium CSS v.2.0.5
 * Copyright (c) 2017\u20132026. Readium Foundation. All rights reserved.
 * Use of this source code is governed by a BSD-style license which is detailed in the
 * LICENSE file present in the project repository where this source code is maintained.
 * Core maintainer: Jiminy Panoz <jiminy.panoz@edrlab.org> 
 * Contributors: 
 * Daniel Weck
 * Hadrien Gardeur
 * Innovimax
 * L. Le Meur
 * Mickae\u0308l Menu
 * k_taka
 */

@namespace url("http://www.w3.org/1999/xhtml");

@namespace epub url("http://www.idpf.org/2007/ops");

@namespace m url("http://www.w3.org/1998/Math/MathML");

@namespace svg url("http://www.w3.org/2000/svg");

:root{
  --RS__compFontFamily:var(--RS__baseFontFamily);
  --RS__codeFontFamily:var(--RS__monospaceTf);

  --RS__typeScale:1.125;
  --RS__baseFontSize:100%;

  --RS__flowSpacing:1.5rem;
  --RS__paraSpacing:0;
  --RS__paraIndent:1em;

  --RS__linkColor:#0000EE;
  --RS__visitedColor:#551A8B;

  --RS__primaryColor:;
  --RS__secondaryColor:;
}

body{
  font-size:var(--RS__baseFontSize);
}

h1, h2, h3, h4, h5, h6{
  font-family:var(--RS__compFontFamily);
}

blockquote, figure, p, pre,
aside, footer, form, hr{
  margin-top:var(--RS__flowSpacing);
  margin-bottom:var(--RS__flowSpacing);
}

p{
  margin-top:var(--RS__paraSpacing);
  margin-bottom:var(--RS__paraSpacing);
  text-indent:var(--RS__paraIndent);
}

h1 + p, h2 + p, h3 + p, h4 + p, h5 + p, h6 + p,
hr + p{
  text-indent:0;
}

pre{
  font-family:var(--RS__codeFontFamily);
}

code, kbd, samp, tt{
  font-family:var(--RS__codeFontFamily);
}

sub, sup{
  position:relative;
  font-size:67.5%;
  line-height:1;
}

sub{
  bottom:-0.2ex;
}

sup{
  bottom:0;
}

:link{
  color:var(--RS__linkColor);
}

:visited{
  color:var(--RS__visitedColor);
}

h1{
  margin-top:calc(var(--RS__flowSpacing) * 2);
  margin-bottom:calc(var(--RS__flowSpacing) * 2);
  font-size:calc(((1em * var(--RS__typeScale)) * var(--RS__typeScale)) * var(--RS__typeScale));
}

h2{
  margin-top:calc(var(--RS__flowSpacing) * 2);
  margin-bottom:var(--RS__flowSpacing);
  font-size:calc((1em * var(--RS__typeScale)) * var(--RS__typeScale));
}

h3{
  margin-top:var(--RS__flowSpacing);
  margin-bottom:var(--RS__flowSpacing);
  font-size:calc(1em * var(--RS__typeScale));
}

h4{
  margin-top:var(--RS__flowSpacing);
  margin-bottom:var(--RS__flowSpacing);
  font-size:1em;
}

h5{
  margin-top:var(--RS__flowSpacing);
  margin-bottom:var(--RS__flowSpacing);
  font-size:1em;
  font-variant:small-caps;
}

h6{
  margin-top:var(--RS__flowSpacing);
  margin-bottom:0;
  font-size:1em;
  text-transform:lowercase;
  font-variant:small-caps;
}

dl, ol, ul{
  margin-top:var(--RS__flowSpacing);
  margin-bottom:var(--RS__flowSpacing);
}

table{
  margin:var(--RS__flowSpacing) 0;
  border:1px solid currentcolor;
  border-collapse:collapse;
  empty-cells:show;
}

thead, tbody, tfoot, table > tr{
  vertical-align:top;
}

th{
  text-align:left;
}

th, td{
  padding:4px;
  border:1px solid currentcolor;
}`});var Ed={};_(Ed,{default:()=>Ig});var Ig,Td=Ie(()=>{Ig=`/*!
 * Readium CSS v.2.0.5
 * Copyright (c) 2017\u20132026. Readium Foundation. All rights reserved.
 * Use of this source code is governed by a BSD-style license which is detailed in the
 * LICENSE file present in the project repository where this source code is maintained.
 * Core maintainer: Jiminy Panoz <jiminy.panoz@edrlab.org> 
 * Contributors: 
 * Daniel Weck
 * Hadrien Gardeur
 * Innovimax
 * L. Le Meur
 * Mickae\u0308l Menu
 * k_taka
 */

@namespace url("http://www.w3.org/1999/xhtml");

@namespace epub url("http://www.idpf.org/2007/ops");

@namespace m url("http://www.w3.org/1998/Math/MathML");

@namespace svg url("http://www.w3.org/2000/svg");

:root{

  --RS__viewportWidth:100%;

  --RS__pageGutter:0;

  --RS__defaultLineLength:100%;

  --RS__colGap:0;

  --RS__colCount:1;

  --RS__colWidth:100vw;
}

@page{
  margin:0 !important;
}

:root{
  position:relative;

  -webkit-column-width:var(--RS__colWidth);
  -moz-column-width:var(--RS__colWidth);
  column-width:var(--RS__colWidth);
  -webkit-column-count:var(--RS__colCount);
  -moz-column-count:var(--RS__colCount);
  column-count:var(--RS__colCount);

  -webkit-column-gap:var(--RS__colGap);
  -moz-column-gap:var(--RS__colGap);
  column-gap:var(--RS__colGap);
  -moz-column-fill:auto;
  column-fill:auto;
  width:var(--RS__viewportWidth);
  height:100vh;
  max-width:var(--RS__viewportWidth);
  max-height:100vh;
  min-width:var(--RS__viewportWidth);
  min-height:100vh;
  padding:0 !important;
  margin:0 !important;
  font-size:1rem !important;
  box-sizing:border-box;
  -webkit-touch-callout:none;
}

body{
  width:100%;
  max-width:var(--RS__defaultLineLength) !important;
  margin:0 auto !important;
  box-sizing:border-box;
}

:root:not([style*="readium-scroll-on"]) body{
  padding:0 var(--RS__pageGutter) !important;
}

:root:not([style*="readium-noOverflow-on"]) body{
  overflow:hidden;
}

@supports (overflow: clip){

   :root:not([style*="readium-noOverflow-on"]){
      overflow:clip;
   }

   :root:not([style*="readium-noOverflow-on"]) body{
      overflow:clip;
      overflow-clip-margin:content-box;
   }
}

:root[style*="readium-scroll-on"]{
  -webkit-columns:auto auto !important;
  -moz-columns:auto auto !important;
  columns:auto auto !important;
  width:auto !important;
  height:auto !important;
  max-width:none !important;
  max-height:none !important;
  min-width:0 !important;
  min-height:0 !important;
}

:root[style*="readium-scroll-on"] body{
  max-width:var(--RS__defaultLineLength) !important;
  box-sizing:border-box !important;
}

:root[style*="readium-scroll-on"]:not([style*="readium-noOverflow-on"]) body{
  overflow:auto;
}

@supports (overflow: clip){

  :root[style*="readium-scroll-on"]:not([style*="readium-noOverflow-on"]){
     overflow:auto;
  }

  :root[style*="readium-scroll-on"]:not([style*="readium-noOverflow-on"]) body{
     overflow:clip;
  }
}

:root[style*="readium-scroll-on"][style*="--RS__scrollPaddingTop"] body{
  padding-top:var(--RS__scrollPaddingTop) !important;
}

:root[style*="readium-scroll-on"][style*="--RS__scrollPaddingBottom"] body{
  padding-bottom:var(--RS__scrollPaddingBottom) !important;
}

:root[style*="readium-scroll-on"][style*="--RS__scrollPaddingLeft"] body{
  padding-left:var(--RS__scrollPaddingLeft) !important;
}

:root[style*="readium-scroll-on"][style*="--RS__scrollPaddingRight"] body{
  padding-right:var(--RS__scrollPaddingRight) !important;
}

:root[style*="--USER__backgroundColor"]{
  background-color:var(--USER__backgroundColor) !important;
}

:root[style*="--USER__backgroundColor"] *{
  background-color:transparent !important;
}

:root[style*="--USER__textColor"]{
  color:var(--USER__textColor) !important;
}

:root[style*="--USER__textColor"] *:not(a){
  color:inherit !important;
  background-color:transparent !important;
  border-color:currentcolor !important;
}

:root[style*="--USER__textColor"] svg text{
  fill:currentcolor !important;
  stroke:none !important;
}

:root[style*="--USER__linkColor"] a:link,
:root[style*="--USER__linkColor"] a:link *{
  color:var(--USER__linkColor) !important;
}

:root[style*="--USER__visitedColor"] a:visited,
:root[style*="--USER__visitedColor"] a:visited *{
  color:var(--USER__visitedColor) !important;
}

:root[style*="--USER__selectionBackgroundColor"][style*="--USER__selectionTextColor"] ::-moz-selection{
  color:var(--USER__selectionTextColor) !important;
  background-color:var(--USER__selectionBackgroundColor) !important;
}

:root[style*="--USER__selectionBackgroundColor"][style*="--USER__selectionTextColor"] ::selection{
  color:var(--USER__selectionTextColor) !important;
  background-color:var(--USER__selectionBackgroundColor) !important;
}

:root[style*="--USER__colCount"]{
  -webkit-column-count:var(--USER__colCount);
  -moz-column-count:var(--USER__colCount);
  column-count:var(--USER__colCount);

  --RS__colWidth:auto;
}

:root[style*="--USER__colCount: 0"],
:root[style*="--USER__colCount:0"]{
  -webkit-column-count:1;
  -moz-column-count:1;
  column-count:1;
}

:root[style*="--USER__colCount: 0"],
:root[style*="--USER__colCount:0"],
:root[style*="--USER__colCount: 1"],
:root[style*="--USER__colCount:1"]{
  --RS__colWidth:100vw;
}

:root[style*="--USER__lineLength"] body{
    max-width:var(--USER__lineLength) !important;
  }

:root[style*="--USER__textAlign"]{
  text-align:var(--USER__textAlign);
}

:root[style*="--USER__textAlign"] body,
:root[style*="--USER__textAlign"] p:not(
  blockquote p,
  figcaption p,
  header p,
  hgroup p,
  :root[style*="readium-experimentalHeaderFiltering-on"] p[class*="title"],
  :root[style*="readium-experimentalHeaderFiltering-on"] div:has(+ *) > h1 + p,
  :root[style*="readium-experimentalHeaderFiltering-on"] div:has(+ *) > p:has(+ h1)
),
:root[style*="--USER__textAlign"] li,
:root[style*="--USER__textAlign"] dd{
  text-align:var(--USER__textAlign) !important;
  -moz-text-align-last:auto !important;
  -epub-text-align-last:auto !important;
  text-align-last:auto !important;
}

:root[style*="--USER__bodyHyphens"]{
  -webkit-hyphens:var(--USER__bodyHyphens) !important;
  -moz-hyphens:var(--USER__bodyHyphens) !important;
  -ms-hyphens:var(--USER__bodyHyphens) !important;
  -epub-hyphens:var(--USER__bodyHyphens) !important;
  hyphens:var(--USER__bodyHyphens) !important;
}

:root[style*="--USER__bodyHyphens"] body,
:root[style*="--USER__bodyHyphens"] p,
:root[style*="--USER__bodyHyphens"] li,
:root[style*="--USER__bodyHyphens"] div,
:root[style*="--USER__bodyHyphens"] dd{
  -webkit-hyphens:var(--USER__bodyHyphens) !important;
  -moz-hyphens:var(--USER__bodyHyphens) !important;
  -ms-hyphens:var(--USER__bodyHyphens) !important;
  -epub-hyphens:var(--USER__bodyHyphens) !important;
  hyphens:var(--USER__bodyHyphens) !important;
}

:root[style*="--USER__fontFamily"]{
  font-family:var(--USER__fontFamily) !important;
}

:root[style*="--USER__fontFamily"] *{
  font-family:revert !important;
}

:root[style*="readium-a11y-on"]{
  font-style:normal !important;
  font-weight:normal !important;
}

:root[style*="readium-a11y-on"] body *:not(code):not(var):not(kbd):not(samp){
  font-family:inherit !important;
  font-style:inherit !important;
  font-weight:inherit !important;
}

:root[style*="readium-a11y-on"] body *:not(a){
  text-decoration:none !important;
}

:root[style*="readium-a11y-on"] body *{
  font-variant-caps:normal !important;
  font-variant-numeric:normal !important;
  font-variant-position:normal !important;
}

:root[style*="readium-a11y-on"] sup,
:root[style*="readium-a11y-on"] sub{
  font-size:1rem !important;
  vertical-align:baseline !important;
}

:root:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] body{
  zoom:var(--USER__fontSize) !important;
}

:root:not([style*="readium-deprecatedFontSize-on"])[style*="readium-iOSPatch-on"][style*="--USER__fontSize"] body{
  -webkit-text-size-adjust:var(--USER__fontSize) !important;
}

@supports selector(figure:has(> img)){

  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] figure:has(> img),
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] figure:has(> video),
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] figure:has(> svg),
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] figure:has(> canvas),
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] figure:has(> iframe),
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] figure:has(> audio),
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] div:has(> img:only-child),
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] div:has(> video:only-child),
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] div:has(> svg:only-child),
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] div:has(> canvas:only-child),
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] div:has(> iframe:only-child),
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] div:has(> audio:only-child),
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] table{
    zoom:calc(100% / var(--USER__fontSize)) !important;
  }

  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] figcaption,
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] caption,
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] td,
  :root[style*="readium-experimentalZoom-on"]:not([style*="readium-deprecatedFontSize-on"]):not([style*="readium-iOSPatch-on"])[style*="--USER__fontSize"] th{
    zoom:var(--USER__fontSize) !important;
  }
}

@supports not (zoom: 1){

  :root[style*="--USER__fontSize"]{
    font-size:var(--USER__fontSize) !important;
  }
}

:root[style*="readium-deprecatedFontSize-on"][style*="--USER__fontSize"]{
  font-size:var(--USER__fontSize) !important;
}

:root[style*="--USER__lineHeight"]{
  line-height:var(--USER__lineHeight) !important;
}

:root[style*="--USER__lineHeight"] body,
:root[style*="--USER__lineHeight"] p,
:root[style*="--USER__lineHeight"] li,
:root[style*="--USER__lineHeight"] div{
  line-height:var(--USER__lineHeight) !important;
}

:root[style*="--USER__paraSpacing"] p{
  margin-top:var(--USER__paraSpacing) !important;
  margin-bottom:var(--USER__paraSpacing) !important;
}

:root[style*="--USER__paraIndent"] p:not(
  blockquote p,
  figcaption p,
  header p,
  hgroup p,
  :root[style*="readium-experimentalHeaderFiltering-on"] p[class*="title"],
  :root[style*="readium-experimentalHeaderFiltering-on"] div:has(+ *) > h1 + p,
  :root[style*="readium-experimentalHeaderFiltering-on"] div:has(+ *) > p:has(+ h1)
){
  text-indent:var(--USER__paraIndent) !important;
}

:root[style*="--USER__paraIndent"] p *{
  text-indent:0 !important;
}

:root[style*="--USER__wordSpacing"] h1,
:root[style*="--USER__wordSpacing"] h2,
:root[style*="--USER__wordSpacing"] h3,
:root[style*="--USER__wordSpacing"] h4,
:root[style*="--USER__wordSpacing"] h5,
:root[style*="--USER__wordSpacing"] h6,
:root[style*="--USER__wordSpacing"] p,
:root[style*="--USER__wordSpacing"] li,
:root[style*="--USER__wordSpacing"] div,
:root[style*="--USER__wordSpacing"] dt,
:root[style*="--USER__wordSpacing"] dd{
  word-spacing:var(--USER__wordSpacing) !important;
}

:root[style*="--USER__letterSpacing"] h1,
:root[style*="--USER__letterSpacing"] h2,
:root[style*="--USER__letterSpacing"] h3,
:root[style*="--USER__letterSpacing"] h4,
:root[style*="--USER__letterSpacing"] h5,
:root[style*="--USER__letterSpacing"] h6,
:root[style*="--USER__letterSpacing"] p,
:root[style*="--USER__letterSpacing"] li,
:root[style*="--USER__letterSpacing"] div,
:root[style*="--USER__letterSpacing"] dt,
:root[style*="--USER__letterSpacing"] dd{
  letter-spacing:var(--USER__letterSpacing) !important;
  font-variant:none !important;
}

:root[style*="--USER__ligatures"]{
  font-variant-ligatures:var(--USER__ligatures) !important;
}

:root[style*="--USER__ligatures"] *{
  font-variant-ligatures:inherit !important;
}

:root[style*="--USER__fontWeight"] body{
  font-weight:var(--USER__fontWeight) !important;
}

:root[style*="--USER__fontWeight"] b,
:root[style*="--USER__fontWeight"] strong{
  font-weight:bolder;
}

:root[style*="--USER__fontWidth"] body{
  font-stretch:var(--USER__fontWidth) !important;
}

:root[style*="--USER__fontOpticalSizing"] body{
  font-optical-sizing:var(--USER__fontOpticalSizing) !important;
}

:root[style*="readium-blend-on"] svg,
:root[style*="readium-blend-on"] img{
  background-color:transparent !important;
  mix-blend-mode:multiply !important;
}

:root[style*="--USER__darkenImages"] img{
  -webkit-filter:brightness(var(--USER__darkenImages)) !important;
  filter:brightness(var(--USER__darkenImages)) !important;
}

:root[style*="readium-darken-on"] img{
  -webkit-filter:brightness(80%) !important;
  filter:brightness(80%) !important;
}

:root[style*="--USER__invertImages"] img{
  -webkit-filter:invert(var(--USER__invertImages)) !important;
  filter:invert(var(--USER__invertImages)) !important;
}

:root[style*="readium-invert-on"] img{
  -webkit-filter:invert(100%) !important;
  filter:invert(100%) !important;
}

:root[style*="--USER__darkenImages"][style*="--USER__invertImages"] img{
  -webkit-filter:brightness(var(--USER__darkenImages)) invert(var(--USER__invertImages)) !important;
  filter:brightness(var(--USER__darkenImages)) invert(var(--USER__invertImages)) !important;
}

:root[style*="readium-darken-on"][style*="--USER__invertImages"] img{
  -webkit-filter:brightness(80%) invert(var(--USER__invertImages)) !important;
  filter:brightness(80%) invert(var(--USER__invertImages)) !important;
}

:root[style*="--USER__darkenImages"][style*="readium-invert-on"] img{
  -webkit-filter:brightness(var(--USER__darkenImages)) invert(100%) !important;
  filter:brightness(var(--USER__darkenImages)) invert(100%) !important;
}

:root[style*="readium-darken-on"][style*="readium-invert-on"] img{
  -webkit-filter:brightness(80%) invert(100%) !important;
  filter:brightness(80%) invert(100%) !important;
}

:root[style*="--USER__invertGaiji"] img[class*="gaiji"]{
  -webkit-filter:invert(var(--USER__invertGaiji)) !important;
  filter:invert(var(--USER__invertGaiji)) !important;
}

:root[style*="readium-invertGaiji-on"] img[class*="gaiji"]{
  -webkit-filter:invert(100%) !important;
  filter:invert(100%) !important;
}

:root[style*="readium-normalize-on"]{
  --USER__typeScale:1.2;
}

:root[style*="readium-normalize-on"] p,
:root[style*="readium-normalize-on"] li,
:root[style*="readium-normalize-on"] div,
:root[style*="readium-normalize-on"] pre,
:root[style*="readium-normalize-on"] dd{
  font-size:1rem !important;
}

:root[style*="readium-normalize-on"] h1{
  font-size:1.75rem !important;
  font-size:calc(((1rem * var(--USER__typeScale)) * var(--USER__typeScale)) * var(--USER__typeScale)) !important;
}

:root[style*="readium-normalize-on"] h2{
  font-size:1.5rem !important;
  font-size:calc((1rem * var(--USER__typeScale)) * var(--USER__typeScale)) !important;
}

:root[style*="readium-normalize-on"] h3{
  font-size:1.25rem !important;
  font-size:calc(1rem * var(--USER__typeScale)) !important;
}

:root[style*="readium-normalize-on"] h4,
:root[style*="readium-normalize-on"] h5,
:root[style*="readium-normalize-on"] h6{
  font-size:1rem !important;
}

:root[style*="readium-normalize-on"] small{
  font-size:smaller !important;
}

:root[style*="readium-normalize-on"] sub,
:root[style*="readium-normalize-on"] sup{
  font-size:67.5% !important;
}

:root[style*="readium-normalize-on"][style*="--USER__typeScale"] h1{
  font-size:calc(((1rem * var(--USER__typeScale)) * var(--USER__typeScale)) * var(--USER__typeScale)) !important;
}

:root[style*="readium-normalize-on"][style*="--USER__typeScale"] h2{
  font-size:calc((1rem * var(--USER__typeScale)) * var(--USER__typeScale)) !important;
}

:root[style*="readium-normalize-on"][style*="--USER__typeScale"] h3{
  font-size:calc(1rem * var(--USER__typeScale)) !important;
}

:root[style*="readium-iPadOSPatch-on"] body{
  -webkit-text-size-adjust:none;
}

:root[style*="readium-iPadOSPatch-on"] p, 
:root[style*="readium-iPadOSPatch-on"] h1, 
:root[style*="readium-iPadOSPatch-on"] h2, 
:root[style*="readium-iPadOSPatch-on"] h3, 
:root[style*="readium-iPadOSPatch-on"] h4, 
:root[style*="readium-iPadOSPatch-on"] h5, 
:root[style*="readium-iPadOSPatch-on"] h6, 
:root[style*="readium-iPadOSPatch-on"] li, 
:root[style*="readium-iPadOSPatch-on"] th, 
:root[style*="readium-iPadOSPatch-on"] td, 
:root[style*="readium-iPadOSPatch-on"] dt, 
:root[style*="readium-iPadOSPatch-on"] dd, 
:root[style*="readium-iPadOSPatch-on"] pre, 
:root[style*="readium-iPadOSPatch-on"] address, 
:root[style*="readium-iPadOSPatch-on"] details, 
:root[style*="readium-iPadOSPatch-on"] summary,
:root[style*="readium-iPadOSPatch-on"] figcaption,
:root[style*="readium-iPadOSPatch-on"] div:not(:has(p, h1, h2, h3, h4, h5, h6, li, th, td, dt, dd, pre, address, aside, details, figcaption, summary)),
:root[style*="readium-iPadOSPatch-on"] aside:not(:has(p, h1, h2, h3, h4, h5, h6, li, th, td, dt, dd, pre, address, aside, details, figcaption, summary)){
  -webkit-text-zoom:reset;
}

:root[style*="readium-iPadOSPatch-on"] abbr, 
:root[style*="readium-iPadOSPatch-on"] b, 
:root[style*="readium-iPadOSPatch-on"] bdi, 
:root[style*="readium-iPadOSPatch-on"] bdo, 
:root[style*="readium-iPadOSPatch-on"] cite, 
:root[style*="readium-iPadOSPatch-on"] code, 
:root[style*="readium-iPadOSPatch-on"] dfn, 
:root[style*="readium-iPadOSPatch-on"] em, 
:root[style*="readium-iPadOSPatch-on"] i, 
:root[style*="readium-iPadOSPatch-on"] kbd, 
:root[style*="readium-iPadOSPatch-on"] mark, 
:root[style*="readium-iPadOSPatch-on"] q, 
:root[style*="readium-iPadOSPatch-on"] rp, 
:root[style*="readium-iPadOSPatch-on"] rt, 
:root[style*="readium-iPadOSPatch-on"] ruby, 
:root[style*="readium-iPadOSPatch-on"] s, 
:root[style*="readium-iPadOSPatch-on"] samp, 
:root[style*="readium-iPadOSPatch-on"] small, 
:root[style*="readium-iPadOSPatch-on"] span, 
:root[style*="readium-iPadOSPatch-on"] strong, 
:root[style*="readium-iPadOSPatch-on"] sub, 
:root[style*="readium-iPadOSPatch-on"] sup, 
:root[style*="readium-iPadOSPatch-on"] time, 
:root[style*="readium-iPadOSPatch-on"] u, 
:root[style*="readium-iPadOSPatch-on"] var{
  -webkit-text-zoom:normal;
}

:root[style*="readium-iPadOSPatch-on"] p:not(:has(b, cite, em, i, q, s, small, span, strong)):first-line{
  -webkit-text-zoom:normal;
}`});var Fd={};_(Fd,{default:()=>Ug});var Ug,zd=Ie(()=>{Ug=`/* Readium CSS
   EBPAJ Fonts Patch module

   A stylesheet improving EBPAJ @font-face declarations to cover all platforms

   Repo: https://github.com/readium/css */

/* EBPAJ template only references fonts from MS Windows\u2026
   so we must reference fonts from other platforms
   and override authors\u2019 stylesheets.
   What we do there is keeping their default value and providing fallbacks.

   /!\\ /!\\ /!\\ /!\\ /!\\
   FYI, you might want to load this polyfill only if you find
   one of the following metadata items in the OPF package:
   - version 1:
     <dc:description id="ebpaj-guide">ebpaj-guide-1.0</dc:description>
   - version 1.1:
     <meta property="ebpaj:guide-version">1.1</meta>
*/

/* 
   Hiragino PostScript Font name lists:
   https://www.screen.co.jp/ga_product/sento/support/QA/ss_psname.html
*/

/* \u6A2A\u7D44\u307F\u7528 (horizontal writing) */

@font-face {
  font-family: "serif-ja";
  src: local("\uFF2D\uFF33 \uFF30\u660E\u671D"), /* for IE */
      local("MS PMincho"), /* \uFF2D\uFF33 \uFF30\u660E\u671D */
      local("HiraMinProN-W3"), local("Hiragino Mincho ProN"), /* \u30D2\u30E9\u30AE\u30CE\u660E\u671D ProN W3 */
      local("HiraMinPro-W3"), local("Hiragino Mincho Pro"), /* \u30D2\u30E9\u30AE\u30CE\u660E\u671D Pro W3 */
      local("YuMin-Medium"), local("YuMincho"), /* \u6E38\u660E\u671D\u4F53(macOS) */
      local("Yu Mincho"), /* \u6E38\u660E\u671D(Windows) */
      local("BIZ UDPMincho"); /* BIZ UDP\u660E\u671D */
}

@font-face {
  font-family: "sans-serif-ja";
  src: local("\uFF2D\uFF33 \uFF30\u30B4\u30B7\u30C3\u30AF"), /* for IE */
       local("MS PGothic"), /* \uFF2D\uFF33 \uFF30\u30B4\u30B7\u30C3\u30AF */
       local("HiraginoSans-W3"), local("Hiragino Sans"), /* \u30D2\u30E9\u30AE\u30CE\u89D2\u30B4\u30B7\u30C3\u30AF */
       local("HiraKakuProN-W3"), local("Hiragino Kaku Gothic ProN"), /* \u30D2\u30E9\u30AE\u30CE\u89D2\u30B4 ProN W3 */
       local("HiraKakuPro-W3"), local("Hiragino Kaku Gothic Pro"), /* \u30D2\u30E9\u30AE\u30CE\u89D2\u30B4 Pro W3 */
       local("\u30D2\u30E9\u30AE\u30CE\u89D2\u30B4 W3"), /* for old  Safari */
       local("HiraginoKaku-W3-90msp-RKSJ-H"), /* \u30D2\u30E9\u30AE\u30CE\u89D2\u30B4 W3(TrueType) */
       local("YuGothic-Medium"), local("YuGothic"), /* \u6E38\u30B4\u30B7\u30C3\u30AF\u4F53(macOS) */
       local("Yu Gothic Medium"), local("Yu Gothic"), /* \u6E38\u30B4\u30B7\u30C3\u30AF(Windows) "Yu Gothic" is a fallback. */
       local("BIZ UDPGothic"); /* BIZ UDP\u30B4\u30B7\u30C3\u30AF */
}

/* \u7E26\u7D44\u307F\u7528 (vertical writing) */

@font-face {
  font-family: "serif-ja-v";
  src: local("\uFF2D\uFF33 \u660E\u671D"), /* for IE */
       local("MS Mincho"), /* \uFF2D\uFF33 \u660E\u671D */
       local("HiraMinProN-W3"), local("Hiragino Mincho ProN"), /* \u30D2\u30E9\u30AE\u30CE\u660E\u671D ProN W3 */
       local("HiraMinPro-W3"), local("Hiragino Mincho Pro"), /* \u30D2\u30E9\u30AE\u30CE\u660E\u671D Pro W3 */
       local("YuMin-Medium"), local("YuMincho"), /* \u6E38\u660E\u671D\u4F53(macOS) */
       local("Yu Mincho"), /* \u6E38\u660E\u671D(Windows) */
       local("BIZ UDMincho"); /*  BIZ UD\u660E\u671D */
}

@font-face {
  font-family: "sans-serif-ja-v";
  src: local("\uFF2D\uFF33 \u30B4\u30B7\u30C3\u30AF"), /* for IE */
       local("MS Gothic"), /* \uFF2D\uFF33 \u30B4\u30B7\u30C3\u30AF */
       local("HiraginoSans-W3"), local("Hiragino Sans"), /* \u30D2\u30E9\u30AE\u30CE\u89D2\u30B4\u30B7\u30C3\u30AF */
       local("HiraKakuProN-W3"), local("Hiragino Kaku Gothic ProN"), /* \u30D2\u30E9\u30AE\u30CE\u89D2\u30B4 ProN W3 */
       local("HiraKakuPro-W3"), local("Hiragino Kaku Gothic Pro"), /* \u30D2\u30E9\u30AE\u30CE\u89D2\u30B4 Pro W3 */
       local("\u30D2\u30E9\u30AE\u30CE\u89D2\u30B4 W3"), /* for old Safari */
       local("HiraKakuDS-W3-83pv-RKSJ-H"), /* \u30D2\u30E9\u30AE\u30CE\u89D2\u30B4 W3(TrueType) */
       local("YuGothic-Medium"), local("YuGothic"), /* \u6E38\u30B4\u30B7\u30C3\u30AF\u4F53(macOS) */
       local("Yu Gothic Medium"), local("Yu Gothic"), /* \u6E38\u30B4\u30B7\u30C3\u30AF(Windows)  "Yu Gothic" is a fallback. */
       local("BIZ UDGothic"); /* BIZ UD\u30B4\u30B7\u30C3\u30AF */
}`});var Xd=hi(Ra=>{var Yd="ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/".split("");Ra.encode=function(i){if(0<=i&&i<Yd.length)return Yd[i];throw new TypeError("Must be between 0 and 63: "+i)};Ra.decode=function(i){var e=65,t=90,o=97,n=122,r=48,a=57,s=43,c=47,l=26,h=52;return e<=i&&i<=t?i-e:o<=i&&i<=n?i-o+l:r<=i&&i<=a?i-r+h:i==s?62:i==c?63:-1}});var Qd=hi(Ea=>{var qd=Xd(),Pa=5,$d=1<<Pa,Jd=$d-1,Zd=$d;function tf(i){return i<0?(-i<<1)+1:(i<<1)+0}function of(i){var e=(i&1)===1,t=i>>1;return e?-t:t}Ea.encode=function(e){var t="",o,n=tf(e);do o=n&Jd,n>>>=Pa,n>0&&(o|=Zd),t+=qd.encode(o);while(n>0);return t};Ea.decode=function(e,t,o){var n=e.length,r=0,a=0,s,c;do{if(t>=n)throw new Error("Expected more digits in base 64 VLQ value.");if(c=qd.decode(e.charCodeAt(t++)),c===-1)throw new Error("Invalid base64 digit: "+e.charAt(t-1));s=!!(c&Zd),c&=Jd,r=r+(c<<a),a+=Pa}while(s);o.value=of(r),o.rest=t}});var Vn=hi(de=>{function nf(i,e,t){if(e in i)return i[e];if(arguments.length===3)return t;throw new Error('"'+e+'" is a required argument.')}de.getArg=nf;var eu=/^(?:([\w+\-.]+):)?\/\/(?:(\w+:\w+)@)?([\w.-]*)(?::(\d+))?(.*)$/,rf=/^data:.+\,.+$/;function fo(i){var e=i.match(eu);return e?{scheme:e[1],auth:e[2],host:e[3],port:e[4],path:e[5]}:null}de.urlParse=fo;function Ui(i){var e="";return i.scheme&&(e+=i.scheme+":"),e+="//",i.auth&&(e+=i.auth+"@"),i.host&&(e+=i.host),i.port&&(e+=":"+i.port),i.path&&(e+=i.path),e}de.urlGenerate=Ui;var af=32;function sf(i){var e=[];return function(t){for(var o=0;o<e.length;o++)if(e[o].input===t){var n=e[0];return e[0]=e[o],e[o]=n,e[0].result}var r=i(t);return e.unshift({input:t,result:r}),e.length>af&&e.pop(),r}}var Ta=sf(function(e){var t=e,o=fo(e);if(o){if(!o.path)return e;t=o.path}for(var n=de.isAbsolute(t),r=[],a=0,s=0;;)if(a=s,s=t.indexOf("/",a),s===-1){r.push(t.slice(a));break}else for(r.push(t.slice(a,s));s<t.length&&t[s]==="/";)s++;for(var c,l=0,s=r.length-1;s>=0;s--)c=r[s],c==="."?r.splice(s,1):c===".."?l++:l>0&&(c===""?(r.splice(s+1,l),l=0):(r.splice(s,2),l--));return t=r.join("/"),t===""&&(t=n?"/":"."),o?(o.path=t,Ui(o)):t});de.normalize=Ta;function tu(i,e){i===""&&(i="."),e===""&&(e=".");var t=fo(e),o=fo(i);if(o&&(i=o.path||"/"),t&&!t.scheme)return o&&(t.scheme=o.scheme),Ui(t);if(t||e.match(rf))return e;if(o&&!o.host&&!o.path)return o.host=e,Ui(o);var n=e.charAt(0)==="/"?e:Ta(i.replace(/\/+$/,"")+"/"+e);return o?(o.path=n,Ui(o)):n}de.join=tu;de.isAbsolute=function(i){return i.charAt(0)==="/"||eu.test(i)};function lf(i,e){i===""&&(i="."),i=i.replace(/\/$/,"");for(var t=0;e.indexOf(i+"/")!==0;){var o=i.lastIndexOf("/");if(o<0||(i=i.slice(0,o),i.match(/^([^\/]+:\/)?\/*$/)))return e;++t}return Array(t+1).join("../")+e.substr(i.length+1)}de.relative=lf;var iu=(function(){var i=Object.create(null);return!("__proto__"in i)})();function ou(i){return i}function cf(i){return nu(i)?"$"+i:i}de.toSetString=iu?ou:cf;function hf(i){return nu(i)?i.slice(1):i}de.fromSetString=iu?ou:hf;function nu(i){if(!i)return!1;var e=i.length;if(e<9||i.charCodeAt(e-1)!==95||i.charCodeAt(e-2)!==95||i.charCodeAt(e-3)!==111||i.charCodeAt(e-4)!==116||i.charCodeAt(e-5)!==111||i.charCodeAt(e-6)!==114||i.charCodeAt(e-7)!==112||i.charCodeAt(e-8)!==95||i.charCodeAt(e-9)!==95)return!1;for(var t=e-10;t>=0;t--)if(i.charCodeAt(t)!==36)return!1;return!0}function df(i,e,t){var o=pt(i.source,e.source);return o!==0||(o=i.originalLine-e.originalLine,o!==0)||(o=i.originalColumn-e.originalColumn,o!==0||t)||(o=i.generatedColumn-e.generatedColumn,o!==0)||(o=i.generatedLine-e.generatedLine,o!==0)?o:pt(i.name,e.name)}de.compareByOriginalPositions=df;function uf(i,e,t){var o;return o=i.originalLine-e.originalLine,o!==0||(o=i.originalColumn-e.originalColumn,o!==0||t)||(o=i.generatedColumn-e.generatedColumn,o!==0)||(o=i.generatedLine-e.generatedLine,o!==0)?o:pt(i.name,e.name)}de.compareByOriginalPositionsNoSource=uf;function mf(i,e,t){var o=i.generatedLine-e.generatedLine;return o!==0||(o=i.generatedColumn-e.generatedColumn,o!==0||t)||(o=pt(i.source,e.source),o!==0)||(o=i.originalLine-e.originalLine,o!==0)||(o=i.originalColumn-e.originalColumn,o!==0)?o:pt(i.name,e.name)}de.compareByGeneratedPositionsDeflated=mf;function pf(i,e,t){var o=i.generatedColumn-e.generatedColumn;return o!==0||t||(o=pt(i.source,e.source),o!==0)||(o=i.originalLine-e.originalLine,o!==0)||(o=i.originalColumn-e.originalColumn,o!==0)?o:pt(i.name,e.name)}de.compareByGeneratedPositionsDeflatedNoLine=pf;function pt(i,e){return i===e?0:i===null?1:e===null?-1:i>e?1:-1}function gf(i,e){var t=i.generatedLine-e.generatedLine;return t!==0||(t=i.generatedColumn-e.generatedColumn,t!==0)||(t=pt(i.source,e.source),t!==0)||(t=i.originalLine-e.originalLine,t!==0)||(t=i.originalColumn-e.originalColumn,t!==0)?t:pt(i.name,e.name)}de.compareByGeneratedPositionsInflated=gf;function ff(i){return JSON.parse(i.replace(/^\)]}'[^\n]*\n/,""))}de.parseSourceMapInput=ff;function yf(i,e,t){if(e=e||"",i&&(i[i.length-1]!=="/"&&e[0]!=="/"&&(i+="/"),e=i+e),t){var o=fo(t);if(!o)throw new Error("sourceMapURL could not be parsed");if(o.path){var n=o.path.lastIndexOf("/");n>=0&&(o.path=o.path.substring(0,n+1))}e=tu(Ui(o),e)}return Ta(e)}de.computeSourceURL=yf});var au=hi(ru=>{var Fa=Vn(),za=Object.prototype.hasOwnProperty,ni=typeof Map<"u";function gt(){this._array=[],this._set=ni?new Map:Object.create(null)}gt.fromArray=function(e,t){for(var o=new gt,n=0,r=e.length;n<r;n++)o.add(e[n],t);return o};gt.prototype.size=function(){return ni?this._set.size:Object.getOwnPropertyNames(this._set).length};gt.prototype.add=function(e,t){var o=ni?e:Fa.toSetString(e),n=ni?this.has(e):za.call(this._set,o),r=this._array.length;(!n||t)&&this._array.push(e),n||(ni?this._set.set(e,r):this._set[o]=r)};gt.prototype.has=function(e){if(ni)return this._set.has(e);var t=Fa.toSetString(e);return za.call(this._set,t)};gt.prototype.indexOf=function(e){if(ni){var t=this._set.get(e);if(t>=0)return t}else{var o=Fa.toSetString(e);if(za.call(this._set,o))return this._set[o]}throw new Error('"'+e+'" is not in the set.')};gt.prototype.at=function(e){if(e>=0&&e<this._array.length)return this._array[e];throw new Error("No element indexed by "+e)};gt.prototype.toArray=function(){return this._array.slice()};ru.ArraySet=gt});var cu=hi(lu=>{var su=Vn();function Sf(i,e){var t=i.generatedLine,o=e.generatedLine,n=i.generatedColumn,r=e.generatedColumn;return o>t||o==t&&r>=n||su.compareByGeneratedPositionsInflated(i,e)<=0}function Kn(){this._array=[],this._sorted=!0,this._last={generatedLine:-1,generatedColumn:0}}Kn.prototype.unsortedForEach=function(e,t){this._array.forEach(e,t)};Kn.prototype.add=function(e){Sf(this._last,e)?(this._last=e,this._array.push(e)):(this._sorted=!1,this._array.push(e))};Kn.prototype.toArray=function(){return this._sorted||(this._array.sort(su.compareByGeneratedPositionsInflated),this._sorted=!0),this._array};lu.MappingList=Kn});var du=hi(hu=>{var yo=Qd(),ie=Vn(),Yn=au().ArraySet,bf=cu().MappingList;function Ke(i){i||(i={}),this._file=ie.getArg(i,"file",null),this._sourceRoot=ie.getArg(i,"sourceRoot",null),this._skipValidation=ie.getArg(i,"skipValidation",!1),this._ignoreInvalidMapping=ie.getArg(i,"ignoreInvalidMapping",!1),this._sources=new Yn,this._names=new Yn,this._mappings=new bf,this._sourcesContents=null}Ke.prototype._version=3;Ke.fromSourceMap=function(e,t){var o=e.sourceRoot,n=new Ke(Object.assign(t||{},{file:e.file,sourceRoot:o}));return e.eachMapping(function(r){var a={generated:{line:r.generatedLine,column:r.generatedColumn}};r.source!=null&&(a.source=r.source,o!=null&&(a.source=ie.relative(o,a.source)),a.original={line:r.originalLine,column:r.originalColumn},r.name!=null&&(a.name=r.name)),n.addMapping(a)}),e.sources.forEach(function(r){var a=r;o!==null&&(a=ie.relative(o,r)),n._sources.has(a)||n._sources.add(a);var s=e.sourceContentFor(r);s!=null&&n.setSourceContent(r,s)}),n};Ke.prototype.addMapping=function(e){var t=ie.getArg(e,"generated"),o=ie.getArg(e,"original",null),n=ie.getArg(e,"source",null),r=ie.getArg(e,"name",null);!this._skipValidation&&this._validateMapping(t,o,n,r)===!1||(n!=null&&(n=String(n),this._sources.has(n)||this._sources.add(n)),r!=null&&(r=String(r),this._names.has(r)||this._names.add(r)),this._mappings.add({generatedLine:t.line,generatedColumn:t.column,originalLine:o!=null&&o.line,originalColumn:o!=null&&o.column,source:n,name:r}))};Ke.prototype.setSourceContent=function(e,t){var o=e;this._sourceRoot!=null&&(o=ie.relative(this._sourceRoot,o)),t!=null?(this._sourcesContents||(this._sourcesContents=Object.create(null)),this._sourcesContents[ie.toSetString(o)]=t):this._sourcesContents&&(delete this._sourcesContents[ie.toSetString(o)],Object.keys(this._sourcesContents).length===0&&(this._sourcesContents=null))};Ke.prototype.applySourceMap=function(e,t,o){var n=t;if(t==null){if(e.file==null)throw new Error(`SourceMapGenerator.prototype.applySourceMap requires either an explicit source file, or the source map's "file" property. Both were omitted.`);n=e.file}var r=this._sourceRoot;r!=null&&(n=ie.relative(r,n));var a=new Yn,s=new Yn;this._mappings.unsortedForEach(function(c){if(c.source===n&&c.originalLine!=null){var l=e.originalPositionFor({line:c.originalLine,column:c.originalColumn});l.source!=null&&(c.source=l.source,o!=null&&(c.source=ie.join(o,c.source)),r!=null&&(c.source=ie.relative(r,c.source)),c.originalLine=l.line,c.originalColumn=l.column,l.name!=null&&(c.name=l.name))}var h=c.source;h!=null&&!a.has(h)&&a.add(h);var d=c.name;d!=null&&!s.has(d)&&s.add(d)},this),this._sources=a,this._names=s,e.sources.forEach(function(c){var l=e.sourceContentFor(c);l!=null&&(o!=null&&(c=ie.join(o,c)),r!=null&&(c=ie.relative(r,c)),this.setSourceContent(c,l))},this)};Ke.prototype._validateMapping=function(e,t,o,n){if(t&&typeof t.line!="number"&&typeof t.column!="number"){var r="original.line and original.column are not numbers -- you probably meant to omit the original mapping entirely and only map the generated position. If so, pass null for the original mapping instead of an object with empty or null values.";if(this._ignoreInvalidMapping)return typeof console<"u"&&console.warn&&console.warn(r),!1;throw new Error(r)}if(!(e&&"line"in e&&"column"in e&&e.line>0&&e.column>=0&&!t&&!o&&!n)){if(e&&"line"in e&&"column"in e&&t&&"line"in t&&"column"in t&&e.line>0&&e.column>=0&&t.line>0&&t.column>=0&&o)return;var r="Invalid mapping: "+JSON.stringify({generated:e,source:o,original:t,name:n});if(this._ignoreInvalidMapping)return typeof console<"u"&&console.warn&&console.warn(r),!1;throw new Error(r)}};Ke.prototype._serializeMappings=function(){for(var e=0,t=1,o=0,n=0,r=0,a=0,s="",c,l,h,d,u=this._mappings.toArray(),m=0,p=u.length;m<p;m++){if(l=u[m],c="",l.generatedLine!==t)for(e=0;l.generatedLine!==t;)c+=";",t++;else if(m>0){if(!ie.compareByGeneratedPositionsInflated(l,u[m-1]))continue;c+=","}c+=yo.encode(l.generatedColumn-e),e=l.generatedColumn,l.source!=null&&(d=this._sources.indexOf(l.source),c+=yo.encode(d-a),a=d,c+=yo.encode(l.originalLine-1-n),n=l.originalLine-1,c+=yo.encode(l.originalColumn-o),o=l.originalColumn,l.name!=null&&(h=this._names.indexOf(l.name),c+=yo.encode(h-r),r=h)),s+=c}return s};Ke.prototype._generateSourcesContent=function(e,t){return e.map(function(o){if(!this._sourcesContents)return null;t!=null&&(o=ie.relative(t,o));var n=ie.toSetString(o);return Object.prototype.hasOwnProperty.call(this._sourcesContents,n)?this._sourcesContents[n]:null},this)};Ke.prototype.toJSON=function(){var e={version:this._version,sources:this._sources.toArray(),names:this._names.toArray(),mappings:this._serializeMappings()};return this._file!=null&&(e.file=this._file),this._sourceRoot!=null&&(e.sourceRoot=this._sourceRoot),this._sourcesContents&&(e.sourcesContent=this._generateSourcesContent(e.sources,e.sourceRoot)),e};Ke.prototype.toString=function(){return JSON.stringify(this.toJSON())};hu.SourceMapGenerator=Ke});var No=class{close(){}links(){return[]}get(e){throw Error("This is an empty fetcher")}};var Io=class{readAsString(){return this.read().then(e=>e===void 0?e:new TextDecoder().decode(e))}readAsJSON(){return this.readAsString().then(e=>e===void 0?e:JSON.parse(e))}readAsXML(){return this.readAsString().then(e=>e===void 0?e:new DOMParser().parseFromString(e,"text/xml"))}};var Uo=class i{constructor(e={}){this.conformsTo=e.conformsTo??[],this.certification=e.certification??null,this.summary=e.summary??null,this.accessMode=e.accessMode??[],this.accessModeSufficient=e.accessModeSufficient??[],this.feature=e.feature??[],this.hazard=e.hazard??[],this.exemption=e.exemption??[]}static deserialize(e){if(!e||typeof e!="object")return;let t=e;return new i({conformsTo:t.conformsTo?t.conformsTo.map(o=>yp.deserialize(o)).filter(o=>o!==void 0):void 0,certification:t.certification?vr.deserialize(t.certification):void 0,summary:t.summary,accessMode:t.accessMode?t.accessMode.map(o=>Sp.deserialize(o)).filter(o=>o!==void 0):void 0,accessModeSufficient:t.accessModeSufficient?t.accessModeSufficient.map(o=>bp.deserialize(o)).filter(o=>o!==void 0):void 0,feature:t.feature?t.feature.map(o=>_p.deserialize(o)).filter(o=>o!==void 0):void 0,hazard:t.hazard?t.hazard.map(o=>vp.deserialize(o)).filter(o=>o!==void 0):void 0,exemption:t.exemption?t.exemption.map(o=>wp.deserialize(o)).filter(o=>o!==void 0):void 0})}serialize(){let e={};return this.conformsTo?.length>0&&(e.conformsTo=this.conformsTo.map(t=>t.serialize())),this.certification!==void 0&&this.certification!==null&&(e.certification=this.certification.serialize()),this.summary!==void 0&&this.summary!==null&&(e.summary=this.summary),this.accessMode?.length>0&&(e.accessMode=this.accessMode.map(t=>t.serialize())),this.accessModeSufficient?.length>0&&(e.accessModeSufficient=this.accessModeSufficient.map(t=>t.serialize())),this.feature?.length>0&&(e.feature=this.feature.map(t=>t.serialize())),this.hazard?.length>0&&(e.hazard=this.hazard.map(t=>t.serialize())),this.exemption?.length>0&&(e.exemption=this.exemption.map(t=>t.serialize())),e}},K=class Re{constructor(e){this.uri=e}static deserialize(e){if(!(!e||typeof e!="string"))return new Re(e)}serialize(){return this.uri}get isWCAGLevelA(){return this===Re.EPUB_A11Y_10_WCAG_20_A||this===Re.EPUB_A11Y_11_WCAG_20_A||this===Re.EPUB_A11Y_11_WCAG_21_A||this===Re.EPUB_A11Y_11_WCAG_22_A}get isWCAGLevelAA(){return this===Re.EPUB_A11Y_10_WCAG_20_AA||this===Re.EPUB_A11Y_11_WCAG_20_AA||this===Re.EPUB_A11Y_11_WCAG_21_AA||this===Re.EPUB_A11Y_11_WCAG_22_AA}get isWCAGLevelAAA(){return this===Re.EPUB_A11Y_10_WCAG_20_AAA||this===Re.EPUB_A11Y_11_WCAG_20_AAA||this===Re.EPUB_A11Y_11_WCAG_21_AAA||this===Re.EPUB_A11Y_11_WCAG_22_AAA}};K.EPUB_A11Y_10_WCAG_20_A=new K("http://www.idpf.org/epub/a11y/accessibility-20170105.html#wcag-a"),K.EPUB_A11Y_10_WCAG_20_AA=new K("http://www.idpf.org/epub/a11y/accessibility-20170105.html#wcag-aa"),K.EPUB_A11Y_10_WCAG_20_AAA=new K("http://www.idpf.org/epub/a11y/accessibility-20170105.html#wcag-aaa"),K.EPUB_A11Y_11_WCAG_20_A=new K("https://www.w3.org/TR/epub-a11y-11#wcag-2.0-a"),K.EPUB_A11Y_11_WCAG_20_AA=new K("https://www.w3.org/TR/epub-a11y-11#wcag-2.0-aa"),K.EPUB_A11Y_11_WCAG_20_AAA=new K("https://www.w3.org/TR/epub-a11y-11#wcag-2.0-aaa"),K.EPUB_A11Y_11_WCAG_21_A=new K("https://www.w3.org/TR/epub-a11y-11#wcag-2.1-a"),K.EPUB_A11Y_11_WCAG_21_AA=new K("https://www.w3.org/TR/epub-a11y-11#wcag-2.1-aa"),K.EPUB_A11Y_11_WCAG_21_AAA=new K("https://www.w3.org/TR/epub-a11y-11#wcag-2.1-aaa"),K.EPUB_A11Y_11_WCAG_22_A=new K("https://www.w3.org/TR/epub-a11y-11#wcag-2.2-a"),K.EPUB_A11Y_11_WCAG_22_AA=new K("https://www.w3.org/TR/epub-a11y-11#wcag-2.2-aa"),K.EPUB_A11Y_11_WCAG_22_AAA=new K("https://www.w3.org/TR/epub-a11y-11#wcag-2.2-aaa");var yp=K,vr=class i{constructor(e=null,t=null,o=null){this.certifiedBy=e,this.credential=t,this.report=o}static deserialize(e){if(!(!e||typeof e!="object"))return new i(e.certifiedBy,e.credential,e.report)}serialize(){let e={};return this.certifiedBy&&(e.certifiedBy=this.certifiedBy),this.credential&&(e.credential=this.credential),this.report&&(e.report=this.report),e}},X=class bc{constructor(e){this.value=e}static deserialize(e){if(!(!e||typeof e!="string"))return new bc(e)}serialize(){return this.value}};X.AUDITORY=new X("auditory"),X.CHART_ON_VISUAL=new X("chartOnVisual"),X.CHEM_ON_VISUAL=new X("chemOnVisual"),X.COLOR_DEPENDENT=new X("colorDependent"),X.DIAGRAM_ON_VISUAL=new X("diagramOnVisual"),X.MATH_ON_VISUAL=new X("mathOnVisual"),X.MUSIC_ON_VISUAL=new X("musicOnVisual"),X.TACTILE=new X("tactile"),X.TEXT_ON_VISUAL=new X("textOnVisual"),X.TEXTUAL=new X("textual"),X.VISUAL=new X("visual");var Sp=X,tt=class di{constructor(e){if(typeof e=="string"){if(!di.VALID_MODES.has(e.toLowerCase()))return;this.value=e.toLowerCase()}else{let t=e.filter(o=>di.VALID_MODES.has(o.toLowerCase()));if(t.length===0)return;this.value=Array.from(new Set(t))}}static deserialize(e){if(!e)return;if(typeof e=="string")return new di(e);if(!Array.isArray(e))return;let t=e.filter(o=>o?di.VALID_MODES.has(o.toLowerCase()):!1);if(t.length!==0)return new di(t)}serialize(){return this.value}};tt.VALID_MODES=new Set(["auditory","tactile","textual","visual"]),tt.AUDITORY=new tt("auditory"),tt.TACTILE=new tt("tactile"),tt.TEXTUAL=new tt("textual"),tt.VISUAL=new tt("visual");var bp=tt,b=class _c{constructor(e){this.value=e}static deserialize(e){if(!(!e||typeof e!="string"))return new _c(e)}serialize(){return this.value}};b.NONE=new b("none"),b.ANNOTATIONS=new b("annotations"),b.ARIA=new b("ARIA"),b.INDEX=new b("index"),b.PAGE_BREAK_MARKERS=new b("pageBreakMarkers"),b.PAGE_NAVIGATION=new b("pageNavigation"),b.PRINT_PAGE_NUMBERS=new b("printPageNumbers"),b.READING_ORDER=new b("readingOrder"),b.STRUCTURAL_NAVIGATION=new b("structuralNavigation"),b.TABLE_OF_CONTENTS=new b("tableOfContents"),b.TAGGED_PDF=new b("taggedPDF"),b.ALTERNATIVE_TEXT=new b("alternativeText"),b.AUDIO_DESCRIPTION=new b("audioDescription"),b.CAPTIONS=new b("captions"),b.CLOSED_CAPTIONS=new b("closedCaptions"),b.DESCRIBED_MATH=new b("describedMath"),b.LONG_DESCRIPTION=new b("longDescription"),b.OPEN_CAPTIONS=new b("openCaptions"),b.SIGN_LANGUAGE=new b("signLanguage"),b.TRANSCRIPT=new b("transcript"),b.DISPLAY_TRANSFORMABILITY=new b("displayTransformability"),b.SYNCHRONIZED_AUDIO_TEXT=new b("synchronizedAudioText"),b.TIMING_CONTROL=new b("timingControl"),b.UNLOCKED=new b("unlocked"),b.CHEM_ML=new b("ChemML"),b.LATEX=new b("latex"),b.LATEX_CHEMISTRY=new b("latex-chemistry"),b.MATH_ML=new b("MathML"),b.MATH_ML_CHEMISTRY=new b("MathML-chemistry"),b.TTS_MARKUP=new b("ttsMarkup"),b.HIGH_CONTRAST_AUDIO=new b("highContrastAudio"),b.HIGH_CONTRAST_DISPLAY=new b("highContrastDisplay"),b.LARGE_PRINT=new b("largePrint"),b.BRAILLE=new b("braille"),b.TACTILE_GRAPHIC=new b("tactileGraphic"),b.TACTILE_OBJECT=new b("tactileObject"),b.FULL_RUBY_ANNOTATIONS=new b("fullRubyAnnotations"),b.HORIZONTAL_WRITING=new b("horizontalWriting"),b.RUBY_ANNOTATIONS=new b("rubyAnnotations"),b.VERTICAL_WRITING=new b("verticalWriting"),b.WITH_ADDITIONAL_WORD_SEGMENTATION=new b("withAdditionalWordSegmentation"),b.WITHOUT_ADDITIONAL_WORD_SEGMENTATION=new b("withoutAdditionalWordSegmentation");var _p=b,q=class vc{constructor(e){this.value=e}static deserialize(e){if(!(!e||typeof e!="string"))return new vc(e)}serialize(){return this.value}};q.FLASHING=new q("flashing"),q.NO_FLASHING_HAZARD=new q("noFlashingHazard"),q.UNKNOWN_FLASHING_HAZARD=new q("unknownFlashingHazard"),q.MOTION_SIMULATION=new q("motionSimulation"),q.NO_MOTION_SIMULATION_HAZARD=new q("noMotionSimulationHazard"),q.UNKNOWN_MOTION_SIMULATION_HAZARD=new q("unknownMotionSimulationHazard"),q.SOUND=new q("sound"),q.NO_SOUND_HAZARD=new q("noSoundHazard"),q.UNKNOWN_SOUND_HAZARD=new q("unknownSoundHazard"),q.UNKNOWN=new q("unknown"),q.NONE=new q("none");var vp=q,Q=class wc{constructor(e){this.value=e}static deserialize(e){if(!(!e||typeof e!="string"))return new wc(e)}serialize(){return this.value}};Q.NONE=new Q("none"),Q.DOCUMENTED=new Q("documented"),Q.LEGAL=new Q("legal"),Q.TEMPORARY=new Q("temporary"),Q.TECHNICAL=new Q("technical"),Q.EAA_DISPROPORTIONATE_BURDEN=new Q("eaa-disproportionate-burden"),Q.EAA_FUNDAMENTAL_ALTERATION=new Q("eaa-fundamental-alteration"),Q.EAA_MICROENTERPRISE=new Q("eaa-microenterprise"),Q.EAA_TECHNICAL_IMPOSSIBILITY=new Q("eaa-technical-impossibility"),Q.EAA_TEMPORARY=new Q("eaa-temporary");var wp=Q;var v=(i=>(i.reflowable="reflowable",i.fixed="fixed",i.scrolled="scrolled",i))(v||{});function xp(i){return i&&Array.isArray(i)?i:void 0}function Ue(i){return i&&typeof i=="string"?[i]:xp(i)}function wr(i){return typeof i=="string"?new Date(i):void 0}function It(i){return isNaN(i)?void 0:i}function st(i){return It(i)!==void 0&&Math.sign(i)>=0?i:void 0}function Ut(i){let e=new Array;return i.forEach(t=>e.push(t)),e}function Dt(i){let e=i.split(",")[0].trim(),t=(e.toLowerCase().startsWith("npt:")?e.slice(4):e).split(":");if(t.length===1){let o=parseFloat(t[0]);return isNaN(o)?void 0:o}if(t.length===2){let o=parseInt(t[0],10),n=parseFloat(t[1]);return isNaN(o)||isNaN(n)?void 0:o*60+n}if(t.length===3){let o=parseInt(t[0],10),n=parseInt(t[1],10),r=parseFloat(t[2]);return isNaN(o)||isNaN(n)||isNaN(r)?void 0:o*3600+n*60+r}}function xc(i){let e=Dt(i);return e!==void 0&&e===0}function kc(i){let e=Math.floor(i),t=Math.floor(e/3600),o=Math.floor(e%3600/60),n=e%60,r=String(o).padStart(2,"0"),a=String(n).padStart(2,"0");return t>0?`${t}:${r}:${a}`:`${o}:${a}`}function bt(i){return i.otherLocations?.get("cssSelector")}function xr(i){return new Map(i.fragments.map(e=>e.startsWith("#")?e.slice(1):e).join("&").split("&").filter(e=>!e.startsWith("#")).map(e=>e.split("=")).filter(e=>e.length===2).map(e=>[e[0].trim().toLowerCase(),e[1].trim()]))}function qi(i){if(!i.fragments.length)return;let e=i.fragments.find(t=>t.length&&!t.includes("="));if(!e){let t=xr(i);t.has("id")?e=t.get("id"):t.has("name")&&(e=t.get("name"))}return e?.startsWith("#")?e.slice(1):e}function kr(i){let e=xr(i).get("t");if(e)return Dt(e)}var Pe=class i{constructor(e){let t,o,n=e.mediaType.replace(/\s/g,"").split(";"),r=n[0].split("/");if(r.length===2){if(t=r[0].toLowerCase().trim(),o=r[1].toLowerCase().trim(),t.length===0||o.length===0)throw new Error("Invalid media type")}else throw new Error("Invalid media type");let a={};for(let u=1;u<n.length;u++){let m=n[u].split("=");if(m.length===2){let p=m[0].toLocaleLowerCase(),g=p==="charset"?m[1].toUpperCase():m[1];a[p]=g}}let s={},c=Object.keys(a);c.sort((u,m)=>u.localeCompare(m)),c.forEach(u=>s[u]=a[u]);let l="";for(let u in s){let m=s[u];l+=`;${u}=${m}`}let h=`${t}/${o}${l}`,d=s.encoding;this.string=h,this.type=t,this.subtype=o,this.parameters=s,this.encoding=d,this.name=e.name,this.fileExtension=e.fileExtension}static parse(e){return new i(e)}get structuredSyntaxSuffix(){let e=this.subtype.split("+");return e.length>1?`+${e[e.length-1]}`:void 0}get charset(){return this.parameters.charset}contains(e){let t=typeof e=="string"?i.parse({mediaType:e}):e;if(!((this.type==="*"||this.type===t.type)&&(this.subtype==="*"||this.subtype===t.subtype)))return!1;let o=new Set(Object.entries(this.parameters).map(([r,a])=>`${r}=${a}`)),n=new Set(Object.entries(t.parameters).map(([r,a])=>`${r}=${a}`));for(let r of Array.from(o.values()))if(!n.has(r))return!1;return!0}matches(e){let t=typeof e=="string"?i.parse({mediaType:e}):e;return this.contains(t)||t.contains(this)}matchesAny(...e){for(let t of e)if(this.matches(t))return!0;return!1}equals(e){return this.string===e.string}get isZIP(){return this.matchesAny(i.ZIP,i.LCP_PROTECTED_AUDIOBOOK,i.LCP_PROTECTED_PDF)||this.structuredSyntaxSuffix==="+zip"}get isJSON(){return this.matchesAny(i.JSON)||this.structuredSyntaxSuffix==="+json"}get isOPDS(){return this.matchesAny(i.OPDS1,i.OPDS1_ENTRY,i.OPDS2,i.OPDS2_PUBLICATION,i.OPDS_AUTHENTICATION)||this.structuredSyntaxSuffix==="+json"}get isHTML(){return this.matchesAny(i.HTML,i.XHTML)}get isBitmap(){return this.matchesAny(i.AVIF,i.BMP,i.GIF,i.JPEG,i.PNG,i.TIFF,i.WEBP)}get isAudio(){return this.type==="audio"}get isVideo(){return this.type==="video"}get isRWPM(){return this.matchesAny(i.READIUM_AUDIOBOOK_MANIFEST,i.DIVINA_MANIFEST,i.READIUM_WEBPUB_MANIFEST)}get isPublication(){return this.matchesAny(i.READIUM_AUDIOBOOK,i.READIUM_AUDIOBOOK_MANIFEST,i.CBZ,i.DIVINA,i.DIVINA_MANIFEST,i.EPUB,i.LCP_PROTECTED_AUDIOBOOK,i.LCP_PROTECTED_PDF,i.LPF,i.PDF,i.W3C_WPUB_MANIFEST,i.READIUM_WEBPUB,i.READIUM_WEBPUB_MANIFEST,i.ZAB)}static get AAC(){return i.parse({mediaType:"audio/aac",fileExtension:"aac"})}static get ACSM(){return i.parse({mediaType:"application/vnd.adobe.adept+xml",name:"Adobe Content Server Message",fileExtension:"acsm"})}static get AIFF(){return i.parse({mediaType:"audio/aiff",fileExtension:"aiff"})}static get AVI(){return i.parse({mediaType:"video/x-msvideo",fileExtension:"avi"})}static get AVIF(){return i.parse({mediaType:"image/avif",fileExtension:"avif"})}static get BINARY(){return i.parse({mediaType:"application/octet-stream"})}static get BMP(){return i.parse({mediaType:"image/bmp",fileExtension:"bmp"})}static get CBZ(){return i.parse({mediaType:"application/vnd.comicbook+zip",name:"Comic Book Archive",fileExtension:"cbz"})}static get CSS(){return i.parse({mediaType:"text/css",fileExtension:"css"})}static get DIVINA(){return i.parse({mediaType:"application/divina+zip",name:"Digital Visual Narratives",fileExtension:"divina"})}static get DIVINA_MANIFEST(){return i.parse({mediaType:"application/divina+json",name:"Digital Visual Narratives",fileExtension:"json"})}static get EPUB(){return i.parse({mediaType:"application/epub+zip",name:"EPUB",fileExtension:"epub"})}static get GIF(){return i.parse({mediaType:"image/gif",fileExtension:"gif"})}static get GZ(){return i.parse({mediaType:"application/gzip",fileExtension:"gz"})}static get HTML(){return i.parse({mediaType:"text/html",fileExtension:"html"})}static get JAVASCRIPT(){return i.parse({mediaType:"text/javascript",fileExtension:"js"})}static get JPEG(){return i.parse({mediaType:"image/jpeg",fileExtension:"jpeg"})}static get JSON(){return i.parse({mediaType:"application/json"})}static get LCP_LICENSE_DOCUMENT(){return i.parse({mediaType:"application/vnd.readium.lcp.license.v1.0+json",name:"LCP License",fileExtension:"lcpl"})}static get LCP_PROTECTED_AUDIOBOOK(){return i.parse({mediaType:"application/audiobook+lcp",name:"LCP Protected Audiobook",fileExtension:"lcpa"})}static get LCP_PROTECTED_PDF(){return i.parse({mediaType:"application/pdf+lcp",name:"LCP Protected PDF",fileExtension:"lcpdf"})}static get LCP_STATUS_DOCUMENT(){return i.parse({mediaType:"application/vnd.readium.license.status.v1.0+json"})}static get LPF(){return i.parse({mediaType:"application/lpf+zip",fileExtension:"lpf"})}static get MP3(){return i.parse({mediaType:"audio/mpeg",fileExtension:"mp3"})}static get MPEG(){return i.parse({mediaType:"video/mpeg",fileExtension:"mpeg"})}static get NCX(){return i.parse({mediaType:"application/x-dtbncx+xml",fileExtension:"ncx"})}static get OGG(){return i.parse({mediaType:"audio/ogg",fileExtension:"oga"})}static get OGV(){return i.parse({mediaType:"video/ogg",fileExtension:"ogv"})}static get OPDS1(){return i.parse({mediaType:"application/atom+xml;profile=opds-catalog"})}static get OPDS1_ENTRY(){return i.parse({mediaType:"application/atom+xml;type=entry;profile=opds-catalog"})}static get OPDS2(){return i.parse({mediaType:"application/opds+json"})}static get OPDS2_PUBLICATION(){return i.parse({mediaType:"application/opds-publication+json"})}static get OPDS_AUTHENTICATION(){return i.parse({mediaType:"application/opds-authentication+json"})}static get OPUS(){return i.parse({mediaType:"audio/opus",fileExtension:"opus"})}static get OTF(){return i.parse({mediaType:"font/otf",fileExtension:"otf"})}static get PDF(){return i.parse({mediaType:"application/pdf",name:"PDF",fileExtension:"pdf"})}static get PNG(){return i.parse({mediaType:"image/png",fileExtension:"png"})}static get READIUM_AUDIOBOOK(){return i.parse({mediaType:"application/audiobook+zip",name:"Readium Audiobook",fileExtension:"audiobook"})}static get READIUM_AUDIOBOOK_MANIFEST(){return i.parse({mediaType:"application/audiobook+json",name:"Readium Audiobook",fileExtension:"json"})}static get READIUM_CONTENT_DOCUMENT(){return i.parse({mediaType:"application/vnd.readium.content+json",name:"Readium Content Document",fileExtension:"json"})}static get READIUM_GUIDED_NAVIGATION_DOCUMENT(){return i.parse({mediaType:"application/guided-navigation+json",name:"Readium Guided Navigation Document",fileExtension:"json"})}static get READIUM_POSITION_LIST(){return i.parse({mediaType:"application/vnd.readium.position-list+json",name:"Readium Position List",fileExtension:"json"})}static get READIUM_WEBPUB(){return i.parse({mediaType:"application/webpub+zip",name:"Readium Web Publication",fileExtension:"webpub"})}static get READIUM_WEBPUB_MANIFEST(){return i.parse({mediaType:"application/webpub+json",name:"Readium Web Publication",fileExtension:"json"})}static get SMIL(){return i.parse({mediaType:"application/smil+xml",fileExtension:"smil"})}static get SVG(){return i.parse({mediaType:"image/svg+xml",fileExtension:"svg"})}static get TEXT(){return i.parse({mediaType:"text/plain",fileExtension:"txt"})}static get TIFF(){return i.parse({mediaType:"image/tiff",fileExtension:"tiff"})}static get TTF(){return i.parse({mediaType:"font/ttf",fileExtension:"ttf"})}static get W3C_WPUB_MANIFEST(){return i.parse({mediaType:"application/x.readium.w3c.wpub+json",name:"Web Publication",fileExtension:"json"})}static get WAV(){return i.parse({mediaType:"audio/wav",fileExtension:"wav"})}static get WEBM_AUDIO(){return i.parse({mediaType:"audio/webm",fileExtension:"webm"})}static get WEBM_VIDEO(){return i.parse({mediaType:"video/webm",fileExtension:"webm"})}static get WEBP(){return i.parse({mediaType:"image/webp",fileExtension:"webp"})}static get WOFF(){return i.parse({mediaType:"font/woff",fileExtension:"woff"})}static get WOFF2(){return i.parse({mediaType:"font/woff2",fileExtension:"woff2"})}static get XHTML(){return i.parse({mediaType:"application/xhtml+xml",fileExtension:"xhtml"})}static get XML(){return i.parse({mediaType:"application/xml",fileExtension:"xml"})}static get ZAB(){return i.parse({mediaType:"application/x.readium.zab+zip",name:"Zipped Audio Book",fileExtension:"zab"})}static get ZIP(){return i.parse({mediaType:"application/zip",fileExtension:"zip"})}};var we=(i=>(i.left="left",i.right="right",i.center="center",i))(we||{}),ui=class i{constructor(e){this.otherProperties=e}get page(){return this.otherProperties.page}static deserialize(e){if(e)return new i(e)}serialize(){return this.otherProperties}add(e){let t=Object.assign({},this.otherProperties);for(let o in e)t[o]=e[o];return new i(t)}};var _t=class{constructor(e){this.uri=e,this.parameters=this.getParameters(e)}getParameters(e){let t=/\{\??([^}]+)\}/g,o=e.match(t);return o?new Set(o.join(",").replace(t,"$1").split(",").map(n=>n.trim())):new Set}expand(e){let t=n=>n.split(",").map(r=>{let a=e[r];return a?encodeURIComponent(a):""}).join(","),o=n=>"?"+n.split(",").map(r=>{let a=r.split("=")[0],s=e[a];return s?`${a}=${encodeURIComponent(s)}`:""}).join("&");return this.uri.replace(/\{(\??)([^}]+)\}/g,(...n)=>n[1]?o(n[2]):t(n[2]))}};var oe=class i{constructor(e){this.fragments=e.fragments?e.fragments:new Array,this.progression=e.progression,this.totalProgression=e.totalProgression,this.position=e.position,this.otherLocations=e.otherLocations}static deserialize(e){if(!e)return;let t=It(e.progression),o=It(e.totalProgression),n=It(e.position),r=new Map,a=new Set(["fragment","fragments","progression","totalProgression","position","otherLocations"]);return Object.entries(e).forEach(([s,c])=>{a.has(s)||r.set(s,c)}),e.otherLocations instanceof Map&&e.otherLocations.forEach((s,c)=>r.set(c,s)),new i({fragments:Ue(e.fragments||e.fragment),progression:t!==void 0&&t>=0&&t<=1?t:void 0,totalProgression:o!==void 0&&o>=0&&o<=1?o:void 0,position:n!==void 0&&n>0?n:void 0,otherLocations:r.size===0?void 0:r})}serialize(){let e={};return this.fragments&&(e.fragments=this.fragments),this.progression!==void 0&&(e.progression=this.progression),this.totalProgression!==void 0&&(e.totalProgression=this.totalProgression),this.position!==void 0&&(e.position=this.position),this.otherLocations&&this.otherLocations.forEach((t,o)=>e[o]=t),e}},ge=class i{constructor(e){this.after=e.after,this.before=e.before,this.highlight=e.highlight}static deserialize(e){if(e)return new i({after:e.after,before:e.before,highlight:e.highlight})}serialize(){let e={};return this.after!==void 0&&(e.after=this.after),this.before!==void 0&&(e.before=this.before),this.highlight!==void 0&&(e.highlight=this.highlight),e}},B=class i{constructor(e){let t=e.href.indexOf("#"),o=t>=0?e.href.slice(t+1):void 0;this.href=t>=0?e.href.slice(0,t):e.href,this.type=e.type,this.title=e.title;let n=e.locations?.fragments,r=o&&(!n||n.length===0);this.locations=e.locations?r?new oe({...e.locations,fragments:[o]}):e.locations:o?new oe({fragments:[o]}):new oe({}),this.text=e.text}static deserialize(e){if(e&&e.href&&e.type)return new i({href:e.href,type:e.type,title:e.title,locations:oe.deserialize(e.locations),text:ge.deserialize(e.text)})}serialize(){let e={href:this.href,type:this.type};return this.title!==void 0&&(e.title=this.title),this.locations&&(e.locations=this.locations.serialize()),this.text&&(e.text=this.text.serialize()),e}copyWithLocations(e){return new i({href:this.href,type:this.type,title:this.title,text:this.text,locations:new oe({...this.locations,...e})})}};var De=class i{constructor(e){this.href=e.href,this.templated=e.templated,this.type=e.type,this.title=e.title,this.rels=e.rels,this.properties=e.properties,this.height=e.height,this.width=e.width,this.size=e.size,this.duration=e.duration,this.bitrate=e.bitrate,this.languages=e.languages,this.alternates=e.alternates,this.children=e.children}static deserialize(e){if(!(!e||typeof e.href!="string"))return new i({href:e.href,templated:e.templated,type:e.type,title:e.title,rels:e.rel?Array.isArray(e.rel)?new Set(e.rel):new Set([e.rel]):void 0,properties:ui.deserialize(e.properties),height:st(e.height),width:st(e.width),size:st(e.size),duration:st(e.duration),bitrate:st(e.bitrate),languages:Ue(e.language),alternates:ne.deserialize(e.alternate),children:ne.deserialize(e.children)})}serialize(){let e={href:this.href};return this.templated!==void 0&&(e.templated=this.templated),this.type!==void 0&&(e.type=this.type),this.title!==void 0&&(e.title=this.title),this.rels&&(e.rel=Ut(this.rels)),this.properties&&(e.properties=this.properties.serialize()),this.height!==void 0&&(e.height=this.height),this.width!==void 0&&(e.width=this.width),this.size!==void 0&&(e.size=this.size),this.duration!==void 0&&(e.duration=this.duration),this.bitrate!==void 0&&(e.bitrate=this.bitrate),this.languages&&(e.language=this.languages),this.alternates&&(e.alternate=this.alternates.serialize()),this.children&&(e.children=this.children.serialize()),e}get mediaType(){return this.type!==void 0?Pe.parse({mediaType:this.type}):Pe.BINARY}toURL(e){let t=this.href.replace(/^(\/)/,"");if(t.length===0)return;let o=e||"/";return o.startsWith("/")&&(o="file://"+o),new URL(t,o).href.replace(/^(file:\/\/)/,"")}get templateParameters(){return this.templated?new _t(this.href).parameters:new Set}expandTemplate(e){return new i({href:new _t(this.href).expand(e),templated:!1})}addProperties(e){let t=i.deserialize(this.serialize());return t.properties=t.properties?t.properties?.add(e):new ui(e),t}get locator(){return new B({href:this.href,type:this.type??"",title:this.title})}},ne=class i{constructor(e){this.items=e}static deserialize(e){if(e&&Array.isArray(e))return new i(e.map(t=>De.deserialize(t)).filter(t=>t!==void 0))}serialize(){return this.items.map(e=>e.serialize())}findWithRel(e){let t=o=>o.rels&&o.rels.has(e);return this.items.find(t)}filterByRel(e){let t=o=>o.rels&&o.rels.has(e);return this.items.filter(t)}findWithHref(e){let t=o=>o.href===e;return this.items.find(t)}findIndexWithHref(e){let t=o=>o.href===e;return this.items.findIndex(t)}findWithMediaType(e){let t=o=>o.mediaType.matches(e);return this.items.find(t)}filterByMediaType(e){let t=o=>o.mediaType.matches(e);return this.items.filter(t)}filterByMediaTypes(e){let t=o=>{for(let n of e)if(o.mediaType.matches(n))return!0;return!1};return this.items.filter(t)}everyIsAudio(){let e=t=>t.mediaType.isAudio;return this.items.length>0&&this.items.every(e)}everyIsBitmap(){let e=t=>t.mediaType.isBitmap;return this.items.length>0&&this.items.every(e)}everyIsHTML(){let e=t=>t.mediaType.isHTML;return this.items.length>0&&this.items.every(e)}everyIsVideo(){let e=t=>t.mediaType.isVideo;return this.items.length>0&&this.items.every(e)}everyMatchesMediaType(e){return Array.isArray(e)?this.items.length>0&&this.items.every(t=>{for(let o of e)return t.mediaType.matches(o);return!1}):this.items.length>0&&this.items.every(t=>t.mediaType.matches(e))}filterLinksHasType(){return this.items.filter(e=>e.type)}};var Ee=(i=>(i.EPUB="https://readium.org/webpub-manifest/profiles/epub",i.AUDIOBOOK="https://readium.org/webpub-manifest/profiles/audiobook",i.DIVINA="https://readium.org/webpub-manifest/profiles/divina",i.PDF="https://readium.org/webpub-manifest/profiles/pdf",i))(Ee||{});var mi=class i{constructor(e,t,o=[],n=[],r=void 0){this._trimmedLinkMap=new Map,this._allItems=e,this.linkMap=t,this._conformsTo=o,this.tocLinks=n,this._tocDepth=r}static build(e,t={}){let o=e.toc?.items??[],n=e.readingOrder.items,{depth:r}=t,a=e.metadata?.conformsTo??[],s=new Map,c=[];for(let l=0;l<n.length;l++){let h=n[l],d=i.bareHref(h.href),u=h.title??i.findTitleInToc(o,d,r),m=i.collectChildrenFromToc(o,d,r,1,s),p={title:u,references:[h.href],children:m.length>0?m:void 0};s.set(p,h),c.push(p)}return new i(c,s,a,o,r)}augment(e){for(let t of this.flatAll){let o=this.linkFor(t);if(!o)continue;let n=e(t,o);n.position!==void 0&&(t.position=n.position),n.scroll!==void 0&&(t.scroll=n.scroll),n.role!==void 0&&(t.role=n.role)}}get depth(){return this._depth}set depth(e){this._depth!==e&&(this._depth=e,this._tocDepth=e,this._items=void 0,this._flat=void 0,this._toc=void 0)}get items(){return this._items||(this._depth!==void 0?(this._trimmedLinkMap=new Map,this._items=i.trimToDepth(this._allItems,this._depth,this.linkMap,this._trimmedLinkMap)):this._items=this._allItems),this._items}locate(e){let t=e.href.split("#")[0],o=kr(e.locations),n=qi(e.locations),r=e.locations.progression;if(o!==void 0){let a=-1/0,s;for(let c of this.flat){if(!this.itemMatchesHref(c,t))continue;let l=this.itemStartTime(c,t);l!==void 0&&l<=o&&l>a&&(a=l,s=c)}if(s)return s}if(n){let a=this.flat.find(s=>this.itemMatchesHref(s,t)?s.references.some(c=>c.split("#")[1]===n):!1);if(a)return a}if(r!==void 0){let a=-1/0,s;for(let l of this.flat){if(!this.itemMatchesHref(l,t))continue;let h=this.itemScrollPosition(l);h!==void 0&&h<=r&&h>a&&(a=h,s=l)}if(s)return s;let c=this.items.find(l=>this.itemMatchesHref(l,t));if(c?.children?.length&&!c.children.some(l=>l.scroll!==void 0)){let l=Math.min(Math.floor(r*c.children.length),c.children.length-1);return c.children[l]}}return this.flat.find(a=>this.itemMatchesHref(a,t))}navigableFrom(e){let t=this.flat.indexOf(e);return{previous:t>0?this.flat[t-1]:void 0,next:t>=0&&t<this.flat.length-1?this.flat[t+1]:void 0}}segmentsForHref(e){let t=e.split("#")[0],o=this.items.find(n=>this.itemMatchesHref(n,t));return o?o.children?.length?o.children:[o]:[]}ancestors(e){return this.ancestorPath(this.items,e)??[]}linkFor(e){return this.linkMap.get(e)??this._trimmedLinkMap.get(e)}get contextualizedToc(){return this._toc||(this._toc=this.tocLinks.length>0?this.buildTocEntries(this.tocLinks,this._tocDepth,1):this._allItems.map(e=>this.entryFor(this.linkFor(e),e))),this._toc}tocEntryFor(e){let t=this.linkFor(e);if(!t)return;let o=this.findTocEntryByLink(this.contextualizedToc,t);return o||this.nearestTocEntryForResource(t.href,e)||this.previousResolvedTocEntry(t)}get flat(){return this._flat||(this._flat=this.flattenItems(this.items)),this._flat}get flatAll(){return this.flattenItems(this._allItems)}static findTitleInToc(e,t,o){let{atStart:n,fragments:r}=i.collectTocCandidates(e,t,o,1);if(n.length>0)return n[0].title;if(r.length===1)return r[0].title}static collectChildrenFromToc(e,t,o,n,r){if(o!==void 0&&n>o)return[];let a=[];for(let s of e){let c=i.bareHref(s.href),l=s.href.startsWith("#");if((c===t||l&&c==="")&&s.title&&!i.isStartOfResource(s.href)){let h=c===""?t+s.href:s.href,d={title:s.title,references:[h]};r.set(d,s),a.push(d)}s.children?.items?.length&&a.push(...i.collectChildrenFromToc(s.children.items,t,o,n+1,r))}return a}static collectTocCandidates(e,t,o,n){if(o!==void 0&&n>o)return{atStart:[],fragments:[]};let r=[],a=[];for(let s of e){let c=i.bareHref(s.href),l=s.href.startsWith("#");if((c===t||l&&c==="")&&s.title&&(i.isStartOfResource(s.href)?r.push(s):a.push(s)),s.children?.items?.length){let h=i.collectTocCandidates(s.children.items,t,o,n+1);r.push(...h.atStart),a.push(...h.fragments)}}return{atStart:r,fragments:a}}static isStartOfResource(e){let t=e.split("#")[1];if(!t)return!0;let o=t.match(/(?:^|&)t=([^&]+)/);return o!==null&&xc(o[1])}get linkToItem(){if(!this._linkToItem){this._linkToItem=new Map;for(let[e,t]of this.linkMap)this._linkToItem.set(t,e)}return this._linkToItem}buildTocEntries(e,t,o){return t!==void 0&&o>t?[]:e.map(n=>{let r=this.linkToItem.get(n)??this.resourceStartItem(n.href),a=n.children?.items?.length?this.buildTocEntries(n.children.items,t,o+1):[];return{...this.entryFor(n,r),children:a.length>0?a:void 0}})}tocLinksFlat(e,t,o){if(t!==void 0&&o>t)return[];let n=[];for(let r of e)n.push(r),r.children?.items?.length&&n.push(...this.tocLinksFlat(r.children.items,t,o+1));return n}entryFor(e,t){let o=this._conformsTo.includes(Ee.AUDIOBOOK);return{link:e,position:!o&&t?.position!==void 0?String(t.position):void 0,timestamp:o&&t?.position!==void 0?kc(t.position):void 0}}resourceStartItem(e){let t=i.bareHref(e);return this._allItems.find(o=>this.itemMatchesHref(o,t))}findTocEntryByLink(e,t){for(let o of e){if(o.link===t)return o;if(o.children){let n=this.findTocEntryByLink(o.children,t);if(n)return n}}}nearestTocEntryForResource(e,t){let o=i.bareHref(e),n=this.tocLinksFlat(this.tocLinks,this._tocDepth,1).filter(h=>i.bareHref(h.href)===o).map(h=>({link:h,item:this.linkToItem.get(h)??this.resourceStartItem(h.href)}));if(n.length===0)return;let r=this._conformsTo.includes(Ee.AUDIOBOOK),a=r?t.position??0:t.scroll??0,s,c=-1/0;for(let h of n){let d=r?h.item?.position??0:h.item?.scroll??0;d<=a&&d>c&&(c=d,s=h)}let l=s??n[0];return this.findTocEntryByLink(this.contextualizedToc,l.link)}previousResolvedTocEntry(e){let t=this._allItems.findIndex(o=>this.linkFor(o)===e);if(t!==-1)for(let o=t-1;o>=0;o--){let n=this.linkFor(this._allItems[o]);if(!n)continue;let r=i.bareHref(n.href),{atStart:a,fragments:s}=i.collectTocCandidates(this.tocLinks,r,this._tocDepth,1),c=a.filter(u=>i.bareHref(u.href)===r),l=s.filter(u=>i.bareHref(u.href)===r),h=c[0]??(l.length>0?l[l.length-1]:void 0);if(!h)continue;let d=this.findTocEntryByLink(this.contextualizedToc,h);if(d)return d}}static trimToDepth(e,t,o,n){return e.map(r=>{let a={...r,children:t>1&&r.children?.length?i.trimToDepth(r.children,t-1,o,n):void 0},s=o.get(r);return s&&n.set(a,s),a})}flattenItems(e){let t=[];for(let o of e)t.push(o),o.children&&t.push(...this.flattenItems(o.children));return t}itemStartTime(e,t){for(let o of e.references){let n=o.indexOf("#"),r=n>=0?o.slice(0,n):o,a=n>=0?o.slice(n+1):void 0;if((r||t)!==t)continue;if(!a)return;let s=a.match(/(?:^|&)t=([^&]+)/);return s?Dt(s[1]):void 0}}itemMatchesHref(e,t){return e.references.some(o=>{let n=o.split("#")[0];return n===t||n===""})}ancestorPath(e,t){for(let o of e){if(o===t)return[];if(o.children){let n=this.ancestorPath(o.children,t);if(n!==null)return[o,...n]}}return null}itemScrollPosition(e){return e.scroll}static bareHref(e){return e.split("#")[0]}};function Cc(i,e){return mi.build(i,e)}function Rc(i,e){let t=mi.build(i,e),o=i.readingOrder.items;if(!(o.length<=1||o.every(a=>a.duration!==void 0)))return t;let n=0,r=new Map(o.map(a=>{let s=n;return n+=a.duration??0,[a.href,s]}));return t.augment((a,s)=>{let c=s.href,l=c.indexOf("#"),h=l>=0?c.slice(0,l):c,d=l>=0?c.slice(l+1):void 0,u=r.get(h)??0,m=d?.match(/(?:^|&)t=([^&]+)/),p=m?Dt(m[1]):void 0;return{position:u+(p??0)}}),t}function Pc(i,e){return i.metadata?.conformsTo?.includes(Ee.AUDIOBOOK)??!1?Rc(i,e):Cc(i,e)}var Ht=class i{constructor(e){this.value=e.value,this.scheme=e.scheme}static deserialize(e){if(e){if(typeof e=="string")return new i({value:e});if(typeof e=="object"&&e.value)return new i({value:e.value,scheme:e.scheme})}}serialize(){return this.scheme?{value:this.value,scheme:this.scheme}:this.value}};var Cr=class pi{constructor(e){this.translations=typeof e=="string"?{[pi.UNDEFINED_LANGUAGE]:e}:e}static deserialize(e){if(e&&(typeof e=="string"||e.constructor===Object))return new pi(e)}serialize(){return this.translations}getTranslation(e){return this.translations[e||pi.UNDEFINED_LANGUAGE]||this.translations[pi.UNDEFINED_LANGUAGE]||this.translations[pi.LANGUAGE_EN]||(Object.values(this.translations).length===0?"":Object.values(this.translations)[0])}};Cr.UNDEFINED_LANGUAGE="und",Cr.LANGUAGE_EN="en";var Be=Cr;var Rr=class i{constructor(e){this.name=e.name,this.sortAs=e.sortAs,this.identifier=e.identifier,this.altIdentifiers=e.altIdentifiers,this.roles=e.roles,this.links=e.links,this.position=e.position}static deserialize(e){if(e)return typeof e=="string"?new i({name:Be.deserialize(e)}):e.name?new i({name:Be.deserialize(e.name),sortAs:Be.deserialize(e.sortAs),identifier:e.identifier,altIdentifiers:e.altIdentifier?Array.isArray(e.altIdentifier)?new Set(e.altIdentifier.map(t=>Ht.deserialize(t)).filter(t=>t!==void 0)):new Set([Ht.deserialize(e.altIdentifier)].filter(t=>t!==void 0)):void 0,roles:e.role?new Set(Ue(e.role)):void 0,links:ne.deserialize(e.links),position:It(e.position)}):void 0}serialize(){let e={name:this.name.serialize()};return this.sortAs!==void 0&&(e.sortAs=this.sortAs.serialize()),this.identifier!==void 0&&(e.identifier=this.identifier),this.altIdentifiers&&(e.altIdentifier=Ut(this.altIdentifiers).map(t=>t.serialize())),this.roles&&(e.role=Ut(this.roles)),this.links&&(e.links=this.links.serialize()),this.position!==void 0&&(e.position=this.position),e}},le=class i{constructor(e){this.items=e}static deserialize(e){if(!e)return;let t=Array.isArray(e)?e:[e];return new i(t.map(o=>Rr.deserialize(o)).filter(o=>o!==void 0))}serialize(){return this.items.map(e=>e.serialize())}};var gi=class i{constructor(e){this.items=e&&e.items?e.items:new Map}static deserialize(e){if(!(e&&typeof e=="object"))return;let t=new Map;return Object.entries(e).forEach(([o,n])=>{let r=le.deserialize(n);r&&r.items.length>0&&t.set(o,r)}),new i({items:t})}serialize(){let e={};return this.items.forEach((t,o)=>e[o]=t.serialize()),e}};var O=(i=>(i.ltr="ltr",i.rtl="rtl",i))(O||{});var Pr=class i{constructor(e){this.name=e.name,this.sortAs=e.sortAs,this.code=e.code,this.scheme=e.scheme,this.links=e.links}static deserialize(e){if(e)return typeof e=="string"?new i({name:Be.deserialize(e)}):e.name?new i({name:Be.deserialize(e.name),sortAs:e.sortAs?Be.deserialize(e.sortAs):void 0,code:e.code,scheme:e.scheme,links:ne.deserialize(e.links)}):void 0}serialize(){let e={name:this.name.serialize()};return this.sortAs!==void 0&&(e.sortAs=this.sortAs.serialize()),this.code!==void 0&&(e.code=this.code),this.scheme!==void 0&&(e.scheme=this.scheme),this.links&&(e.links=this.links.serialize()),e}},Do=class i{constructor(e){this.items=e}static deserialize(e){if(!e)return;let t=Array.isArray(e)?e:[e];return new i(t.map(o=>Pr.deserialize(o)).filter(o=>o!==void 0))}serialize(){return this.items.map(e=>e.serialize())}};var kp=(i=>(i.all="all",i.none="none",i))(kp||{}),Ho=class i{constructor(e){this.reservation=e.reservation,this.policy=e.policy}static deserialize(e){if(e)return new i({reservation:e.reservation,policy:e.policy})}serialize(){let e={};return this.reservation!==void 0&&(e.reservation=this.reservation),this.policy!==void 0&&(e.policy=this.policy),e}};var Ec=class Er{constructor(e){this.title=e.title,this.typeUri=e.typeUri,this.conformsTo=e.conformsTo,this.identifier=e.identifier,this.altIdentifier=e.altIdentifier,this.subtitle=e.subtitle,this.sortAs=e.sortAs,this.artists=e.artists,this.authors=e.authors,this.colorists=e.colorists,this.contributors=e.contributors,this.editors=e.editors,this.illustrators=e.illustrators,this.inkers=e.inkers,this.letterers=e.letterers,this.narrators=e.narrators,this.pencilers=e.pencilers,this.translators=e.translators,this.languages=e.languages,this.description=e.description,this.publishers=e.publishers,this.imprints=e.imprints,this.published=e.published,this.modified=e.modified,this.subjects=e.subjects,this.belongsTo=e.belongsTo,this.belongsToCollections=e.belongsToCollections,this.belongsToSeries=e.belongsToSeries,this.belongsToCollections&&this.belongsToCollections.items.length>0&&(this.belongsTo||(this.belongsTo=new gi),this.belongsTo.items.set("collection",this.belongsToCollections)),this.belongsToSeries&&this.belongsToSeries.items.length>0&&(this.belongsTo||(this.belongsTo=new gi),this.belongsTo.items.set("series",this.belongsToSeries)),this.layout=e.layout,this.readingProgression=e.readingProgression,this.duration=e.duration,this.numberOfPages=e.numberOfPages,this.accessibility=e.accessibility,this.tdm=e.tdm,this.otherMetadata=e.otherMetadata}static deserialize(e){if(!(e&&e.title))return;let t=Be.deserialize(e.title),o=e["@type"],n=Ue(e.conformsTo),r=e.identifier,a=Ht.deserialize(e.altIdentifier),s=Be.deserialize(e.subtitle),c=Be.deserialize(e.sortAs),l=le.deserialize(e.artist),h=le.deserialize(e.author),d=le.deserialize(e.colorist),u=le.deserialize(e.contributor),m=le.deserialize(e.editor),p=le.deserialize(e.illustrator),g=le.deserialize(e.inker),f=le.deserialize(e.letterer),y=le.deserialize(e.narrator),w=le.deserialize(e.penciler),x=le.deserialize(e.translator),C=Ue(e.language),T=e.description,Y=le.deserialize(e.publisher),W=le.deserialize(e.imprint),V=wr(e.published),ci=wr(e.modified),k=Do.deserialize(e.subject),$=gi.deserialize(e.belongsTo),Xi=Uo.deserialize(e.accessibility),Nt=e.layout,et=e.readingProgression,ap=st(e.duration),sp=st(e.numberOfPages),lp=Ho.deserialize(e.tdm),Mo=Object.assign({},e);return Er.mappedProperties.forEach(cp=>delete Mo[cp]),Object.keys(Mo).length===0&&(Mo=void 0),new Er({title:t,typeUri:o,conformsTo:n,identifier:r,altIdentifier:a,subtitle:s,sortAs:c,artists:l,authors:h,colorists:d,contributors:u,editors:m,illustrators:p,inkers:g,letterers:f,narrators:y,pencilers:w,translators:x,languages:C,description:T,publishers:Y,imprints:W,published:V,modified:ci,subjects:k,belongsTo:$,layout:Nt,readingProgression:et,duration:ap,numberOfPages:sp,accessibility:Xi,tdm:lp,otherMetadata:Mo})}serialize(){let e={title:this.title.serialize()};if(this.typeUri!==void 0&&(e["@type"]=this.typeUri),this.conformsTo&&(e.conformsTo=this.conformsTo),this.identifier!==void 0&&(e.identifier=this.identifier),this.altIdentifier&&(e.altIdentifier=this.altIdentifier.serialize()),this.subtitle&&(e.subtitle=this.subtitle.serialize()),this.sortAs&&(e.sortAs=this.sortAs.serialize()),this.editors&&(e.editor=this.editors.serialize()),this.artists&&(e.artist=this.artists.serialize()),this.authors&&(e.author=this.authors.serialize()),this.colorists&&(e.colorist=this.colorists.serialize()),this.contributors&&(e.contributor=this.contributors.serialize()),this.illustrators&&(e.illustrator=this.illustrators.serialize()),this.letterers&&(e.letterer=this.letterers.serialize()),this.narrators&&(e.narrator=this.narrators.serialize()),this.pencilers&&(e.penciler=this.pencilers.serialize()),this.translators&&(e.translator=this.translators.serialize()),this.inkers&&(e.inker=this.inkers.serialize()),this.languages&&(e.language=this.languages),this.description!==void 0&&(e.description=this.description),this.publishers&&(e.publisher=this.publishers.serialize()),this.imprints&&(e.imprint=this.imprints.serialize()),this.published!==void 0&&(e.published=this.published.toISOString()),this.modified!==void 0&&(e.modified=this.modified.toISOString()),this.subjects&&(e.subject=this.subjects.serialize()),this.belongsTo&&(e.belongsTo=this.belongsTo.serialize()),this.layout&&(e.layout=this.layout),this.readingProgression&&(e.readingProgression=this.readingProgression),this.duration!==void 0&&(e.duration=this.duration),this.numberOfPages!==void 0&&(e.numberOfPages=this.numberOfPages),this.accessibility&&(e.accessibility=this.accessibility.serialize()),this.tdm&&(e.tdm=this.tdm.serialize()),this.otherMetadata){let t=this.otherMetadata;Object.keys(t).forEach(o=>e[o]=t[o])}return e}get effectiveLayout(){if(!this.conformsTo)return null;for(let e of this.conformsTo)switch(e){case Ee.EPUB:return this.layout||v.reflowable;case Ee.DIVINA:return this.layout===v.reflowable?v.fixed:this.layout||v.fixed;case Ee.AUDIOBOOK:case Ee.PDF:return null}return null}get effectiveReadingProgression(){if(this.readingProgression)return this.readingProgression;if(this.languages?.length!==1)return O.ltr;let e=this.languages[0].toLowerCase();if(e==="zh-hant"||e==="zh-tw")return O.rtl;switch(e.split("-")[0]){case"ar":return O.rtl;case"fa":return O.rtl;case"he":return O.rtl;default:return O.ltr}}};Ec.mappedProperties=["title","@type","conformsTo","identifier","altIdentifier","subtitle","sortAs","artist","author","colorist","contributor","editor","illustrator","inker","letterer","narrator","penciler","translator","language","description","publisher","imprint","published","modified","subject","belongsTo","layout","readingProgression","duration","numberOfPages","accessibility","tdm"];var Tc=Ec;var $i=class i{constructor(e){this.metadata=e.metadata,this.links=e.links,this.subcollections=e.subcollections}static deserialize(e){if(!e)return;let t,o,n;if(Array.isArray(e))t=ne.deserialize(e);else if(typeof e=="object")t=ne.deserialize(e.links),o=new Map,e.metadata&&Object.entries(e.metadata).forEach(([r,a])=>{o?.set(r,a)}),n=i.deserializeCollections(e);else return;if(!(!t||t.items.length===0))return new i({metadata:o?.size?o:void 0,links:t,subcollections:n?.size?n:void 0})}static deserializeCollections(e){if(!e)return;let t=new Map;return Object.entries(e).forEach(([o,n])=>{if(o!=="links"&&o!=="metadata"){let r=i.deserialize(n);if(r){let a=new Array;a.push(r),t.set(o,a)}else if(Array.isArray(n)){let a=n.map(s=>i.deserialize(s)).filter(s=>s!==void 0);t.set(o,a)}}}),t.size?t:void 0}serialize(){let e={};return this.metadata&&(e.metadata={},this.metadata.forEach((t,o)=>e.metadata[o]=t)),this.links.items.length&&(e.links=this.links.serialize()),i.serializeCollection(e,this.subcollections),e}static serializeCollection(e,t){t&&t.size>0&&t.forEach((o,n)=>{o.length===1?e[n]=o[0].serialize():e[n]=o.map(r=>r.serialize())})}};var Wo=class i{constructor(e){this.context=e.context,this.metadata=e.metadata,this.links=e.links,this.readingOrder=e.readingOrder,this.resources=e.resources,this.toc=e.toc,this.subcollections=e.subcollections}static deserialize(e){if(!e)return;let t=Tc.deserialize(e.metadata);if(!t)return;let o=ne.deserialize(e.links),n=ne.deserialize(e.readingOrder?e.readingOrder:e.spine);if(!n)return;let r=new Set(["@context","metadata","links","readingOrder","spine","resources","toc"]),a={};return Object.keys(e).forEach(s=>{r.has(s)||(a[s]=e[s])}),new i({context:Ue(e["@context"]),metadata:t,links:o,readingOrder:n,resources:ne.deserialize(e.resources),toc:ne.deserialize(e.toc),subcollections:$i.deserializeCollections(a)})}serialize(){let e={};return this.context!==void 0&&(e["@context"]=this.context),e.metadata=this.metadata.serialize(),this.links!==void 0&&(e.links=this.links.serialize()),e.readingOrder=this.readingOrder.serialize(),this.resources&&(e.resources=this.resources.serialize()),this.toc&&(e.toc=this.toc.serialize()),$i.serializeCollection(e,this.subcollections),e}linkWithRel(e){let t=new Array;t.push(this.readingOrder),this.resources&&t.push(this.resources),this.links&&t.push(this.links);let o;for(let n of t)if(o=n.findWithRel(e),o!==void 0)return o;return o}linksWithRel(e){let t=[];return t.push(this.readingOrder.filterByRel(e)),this.resources&&t.push(this.resources.filterByRel(e)),this.links&&t.push(this.links.filterByRel(e)),t.reduce((o,n)=>o.concat(n),[])}locatorFromLink(e){let t=e.href.split("#")[0],o=this.linkWithHref(t);if(!o)return;let n=o.type;if(!n)return;let r=e.href.includes("#");return new B({href:e.href,type:n,title:o.title??e.title,locations:new oe({progression:r?void 0:0})})}linkWithHref(e){let t=s=>{let c;for(let h of s)if(c=h.findWithHref(e),c!==void 0)return c;let l=new Array;return s.forEach(h=>{let d=[];for(let u of h.items)u.alternates&&d.push(u.alternates),u.children&&d.push(u.children);l.push(...d)}),l.length>0&&(c=t(l)),c},o=[];o.push(this.readingOrder),this.resources&&o.push(this.resources),this.links&&o.push(this.links);let n=t(o);if(n!==void 0)return n;let r=e.split(/[#]/);if(r.length<2)return;let a=r[0];return this.linkWithHref(a)}get baseURL(){let e=this.links?.items.find(t=>t.rels&&t.rels.has("self"));if(e){let t=e.href;if(t){let o=t.lastIndexOf("/"),n=o===-1?void 0:t.substring(o+1);t=t.replace(new RegExp("/?$query$"),""),t=t.replace(new RegExp("//$"),""),n&&(t=t.replace(new RegExp(n+"$"),""))}return t}}setSelfLink(e){this.links||(this.links=new ne([])),this.links.items=this.links.items.filter(t=>t.rels===void 0||!t.rels?.has("self")),this.links.items.push(new De({href:e,type:Pe.READIUM_WEBPUB_MANIFEST.string,rels:new Set(["self"])}))}};var Bo=class i{constructor(e){this.links=e.links,this.guided=e.guided}static deserialize(e){if(e)return new i({links:ne.deserialize(e.links),guided:Fr.deserializeArray(e.guided)})}serialize(){let e={};return this.links!==void 0&&(e.links=this.links.serialize()),this.guided!==void 0&&(e.guided=this.guided.map(t=>t.serialize())),e}},Tr=class i{constructor(e){this.plain=e.plain,this.ssml=e.ssml,this.language=e.language}static deserialize(e){if(e!=null){if(typeof e=="string")return new i({plain:e});if(e.plain||e.ssml||e.language)return new i({plain:e.plain,ssml:e.ssml,language:e.language})}}serialize(){let e={};return this.plain!==void 0&&(e.plain=this.plain),this.ssml!==void 0&&(e.ssml=this.ssml),this.language!==void 0&&(e.language=this.language),Object.keys(e).length>0?e:void 0}},Fr=class i{constructor(e){this.audioref=e.audioref,this.children=e.children,this.imgref=e.imgref,this.role=e.role,this.level=e.level!==void 0?Math.min(6,Math.max(1,e.level)):void 0,this.text=e.text,this.textref=e.textref,this.description=e.description}get plainText(){return this.text?.plain}get ssmlText(){return this.text?.ssml}get textLanguage(){return this.text?.language}static deserialize(e){if(e)return new i({audioref:e.audioref,children:i.deserializeArray(e.children),imgref:e.imgref,role:e.role?new Set(Ue(e.role)):void 0,level:typeof e.level=="number"?e.level:void 0,text:Tr.deserialize(e.text),textref:e.textref,description:i.deserialize(e.description)})}static deserializeArray(e){if(Array.isArray(e))return e.map(t=>i.deserialize(t)).filter(t=>t!==void 0)}serialize(){let e={};if(this.audioref!==void 0&&(e.audioref=this.audioref),this.children!==void 0&&(e.children=this.children.map(t=>t.serialize())),this.imgref!==void 0&&(e.imgref=this.imgref),this.role!==void 0&&(e.role=Ut(this.role)),this.level!==void 0&&(e.level=this.level),this.text!==void 0){let t=this.text.serialize();t!==void 0&&(e.text=t)}return this.textref!==void 0&&(e.textref=this.textref),this.description&&(e.description=this.description.serialize()),e}get audioFile(){return this.audioref?.split("#")[0]}get audioTime(){if(this.audioref?.includes("#"))return this.audioref.split("#",2)[1]}get textFile(){return this.textref?.split("#")[0]}get fragmentId(){if(this.textref?.includes("#"))return this.textref.split("#",2)[1]}get clip(){let e=this.audioFile;if(!e)return;let t=this.audioTime,o={audioResource:e,fragmentId:this.fragmentId};if(!t)return o;let n=this.parseTimer(t);return o.start=n[0],o.end=n[1],o}parseTimer(e){if(!e||!e.startsWith("t="))return[void 0,void 0];let t=e.substring(2).split(",").map(o=>parseFloat(o));return t.length===1?[isNaN(t[0])?void 0:t[0],void 0]:t.length>2?[void 0,void 0]:[isNaN(t[0])?void 0:t[0],isNaN(t[1])?void 0:t[1]]}};var jo=class{constructor(e){this.fetcher=new No,e.fetcher&&(this.fetcher=e.fetcher),this.manifest=e.manifest,this.context=e.manifest.context,this.metadata=e.manifest.metadata,this.links=e.manifest.links,this.readingOrder=e.manifest.readingOrder,this.resources=e.manifest.resources,this.toc=e.manifest.toc,this.subcollections=e.manifest.subcollections}get timeline(){return this._timeline||(this._timeline=Pc(this)),this._timeline}get baseURL(){return this.manifest.baseURL}linkWithHref(e){return this.manifest.linkWithHref(e)}linksWithRole(e){let t=this.subcollections?.get(e);return t&&t.length>0?t[0].links:void 0}linksWithRel(e){return this.manifest.linksWithRel(e)}linkWithRel(e){return this.manifest.linkWithRel(e)}getCover(){let e=[this.links,this.resources,this.readingOrder].filter(Boolean);for(let t of e){let o=t.items.find(n=>n.rels?.has("cover"));if(o)return o}for(let t of e){let o=t.items.find(n=>n.mediaType.isBitmap||n.mediaType.matches(Pe.SVG));if(o)return o}}async positionsFromManifest(){let e=this.manifest.links?.findWithMediaType("application/vnd.readium.position-list+json");if(e===void 0)return[];let t=await this.get(e).readAsJSON();return t.total?t.positions.map(o=>B.deserialize(o)).filter(o=>o!==void 0):[]}async guideForLink(e){let t=a=>a.alternates?.findWithMediaType("application/guided-navigation+json"),o=t(e);if(!o){let a=this.linkWithHref(e.href);a!==void 0&&(o=t(a))}if(o||(o=this.manifest.links?.findWithMediaType("application/guided-navigation+json")),!o)return;let n=o.href;if(o.templated){let a=new _t(n),s={};a.parameters.has("ref")&&(s.ref=e.href),n=new _t(n).expand(s)}let r=await this.get(new De({href:n})).readAsJSON();return Bo.deserialize(r)}get(e){return this.fetcher.get(e)}};var Cp=Math.pow(2,32),Fc=()=>Math.round(Math.random()*Cp).toString(36),fi=()=>`${Math.round(performance.now())}-${Fc()}-${Fc()}`;var vt=1,Ji=class{constructor(e){this.destination=null,this.registrar=new Map,this.origin="",this.channelId="",this.receiver=this.receive.bind(this),this.preLog=[],this.wnd=e,e.addEventListener("message",this.receiver)}receive(e){if(e.source===null)throw Error("Event source is null");if(typeof e.data!="object")return;let t=e.data;if(!(!("_readium"in t)||!t._readium||t._readium<=0)){if(t.key==="_ping"){if(!this.destination){if(this.destination=e.source,this.origin=e.origin,this.channelId=t._channel,t._readium!==vt){t._readium>vt?this.send("error",`received comms version ${t._readium} higher than ${vt}`):this.send("error",`received comms version ${t._readium} lower than ${vt}`),this.destination=null,this.origin="",this.channelId="";return}this.send("_pong",void 0),this.preLog.forEach(o=>this.send("log",o)),this.preLog=[]}return}else if(this.channelId){if(t._channel!==this.channelId||e.origin!==this.origin)return}else return;this.handle(t)}}handle(e){let t=this.registrar.get(e.key);if(!t||t.length===0){e.strict&&this.send("_unhandled",e);return}t.forEach(o=>o.cb(e.data,n=>{this.send("_ack",n,e.id)}))}register(e,t,o){Array.isArray(e)||(e=[e]),e.forEach(n=>{let r=this.registrar.get(n);if(r&&r.length>=0){if(r.find(a=>a.module===t))throw new Error(`Trying to register another callback for combination of event ${n} and module ${t}`);r.push({cb:o,module:t}),this.registrar.set(n,r)}else this.registrar.set(n,[{cb:o,module:t}])})}unregister(e,t){Array.isArray(e)||(e=[e]),e.forEach(o=>{let n=this.registrar.get(o);!n||n.length===0||n.splice(n.findIndex(r=>r.module===t),1)})}unregisterAll(e){this.registrar.forEach((t,o)=>this.registrar.set(o,t.filter(n=>n.module!==e)))}log(...e){this.destination?this.send("log",e):this.preLog.push(e)}get ready(){return!!this.destination}destroy(){this.destination=null,this.channelId="",this.preLog=[],this.registrar.clear(),this.wnd.removeEventListener("message",this.receiver)}send(e,t,o=void 0,n=[]){if(!this.destination)throw Error("Attempted to send comms message before destination has been initialized");let r={_readium:vt,_channel:this.channelId,id:o??fi(),key:e,data:t};try{this.destination.postMessage(r,{targetOrigin:this.origin,transfer:n})}catch(a){if(n.length>0)throw a;this.destination.postMessage(r,this.origin,n)}}};var Te=class{};var zc="readium-snapper-style",zr=class Go extends Te{constructor(){super(...arguments),this.protected=!1,this.timelineEntries=new Map,this.cachedFragmentIds=[],this.sortedFragmentIds=[],this.cachedFragmentStarts=new Map}static inDomOrder(e,t,o){let n=e.get(t),r=e.get(o);return!n||!r?0:n.compareDocumentPosition(r)&Node.DOCUMENT_POSITION_FOLLOWING?-1:1}updateTimelineEntries(e,t){this.cachedFragmentIds=e,this.timelineEntries.clear(),this.cachedFragmentStarts.clear();for(let o of e){let n=t.document.getElementById(o);n&&this.timelineEntries.set(o,n)}this.sortedFragmentIds=Array.from(this.timelineEntries.keys()).sort((o,n)=>Go.inDomOrder(this.timelineEntries,o,n)),this.refreshFragmentStarts()}refreshFragmentStarts(){for(let[e,t]of this.timelineEntries)this.cachedFragmentStarts.set(e,this.fragmentStart(t))}fragmentStart(e){return 0}currentScrollExtent(){return{pos:0,size:0}}nearestPrecedingTimelineEntry(e){let t;for(let o of this.sortedFragmentIds){let n=this.timelineEntries.get(o),r=n.compareDocumentPosition(e);if(n===e||n.contains(e)||(r&Node.DOCUMENT_POSITION_FOLLOWING)!==0)t=o;else break}return t}fragmentFromGeometry(){for(let t of this.sortedFragmentIds){let o=this.timelineEntries.get(t);if(this.inCenterBand(o))return t}let e;for(let t of this.sortedFragmentIds){let o=this.timelineEntries.get(t);if(this.hasScrolledPast(o))e=t;else break}return e}firstFragmentIfReached(){let e=this.sortedFragmentIds[0];if(e===void 0)return;let t=this.timelineEntries.get(e);return this.hasScrolledPast(t)?e:void 0}currentTimelineFragment(){let{pos:e,size:t}=this.currentScrollExtent(),o=e+t/2,n;for(let r of this.sortedFragmentIds){let a=this.cachedFragmentStarts.get(r);if(a!==void 0)if(a<=o)n=r;else break}return n}sortedVisibleFragmentIds(){let{pos:e,size:t}=this.currentScrollExtent(),o=e+t,n=-1,r=-1;for(let a=0;a<this.sortedFragmentIds.length;a++){let s=this.cachedFragmentStarts.get(this.sortedFragmentIds[a]);s!==void 0&&(s<=e&&(n=a),s<o&&(r=a))}return n<0&&(n=0),r<n?[]:this.sortedFragmentIds.slice(n,r+1)}inCenterBand(e){return!1}buildStyles(){return`
        html, body {
            touch-action: manipulation;
            user-select: ${this.protected?"none":"auto"};
        }`}mount(e,t){let o=e.document.createElement("style");return o.dataset.readium="true",o.id=zc,o.textContent=this.buildStyles(),e.document.head.appendChild(o),t.register("protect",Go.moduleName,(n,r)=>{this.protected=!0,o.textContent=this.buildStyles(),r(!0)}),t.register("unprotect",Go.moduleName,(n,r)=>{this.protected=!1,o.textContent=this.buildStyles(),r(!0)}),t.log("Snapper Mounted"),!0}unmount(e,t){return e.document.getElementById(zc)?.remove(),this.timelineEntries.clear(),this.cachedFragmentIds=[],this.sortedFragmentIds=[],this.cachedFragmentStarts.clear(),t.log("Snapper Unmounted"),!0}};zr.moduleName="snapper",zr.CENTER_TOLERANCE=.01;var ue=zr;function Lc(i){return(i.document.documentElement.dir||i.document.body.dir).toLowerCase()==="rtl"}function Lr(i){return(i.getComputedStyle(i.document.documentElement).writingMode||i.getComputedStyle(i.document.body).writingMode)==="vertical-lr"}function Rp(i){let e=i.getComputedStyle(i.document.documentElement).writingMode||i.getComputedStyle(i.document.body).writingMode;return e==="vertical-rl"||e==="vertical-lr"}function yi(i){let e=Rp(i),t=e&&Lr(i),o=i.innerWidth,n=i.innerHeight,r=i.document.scrollingElement,a=r.scrollLeft,s=r.scrollTop,c=parseInt(i.getComputedStyle(i.document.documentElement).getPropertyValue("column-count")),l=e&&!t?r.scrollWidth-o+a:a,h=s;return{isVertical:e,isVertLR:t,viewportInlineSize:e?n:o,viewportBlockSize:e?o:n,pageInlineSize:e?n:o/(c||1),xDocOffset:l,yDocOffset:h,inlineScrollOffset:e?h:l,blockScrollOffset:e?l:h,inlineStart:d=>e?d.top:d.left,blockStart:d=>e?d.left:d.top,inlineSize:d=>e?d.height:d.width,blockSize:d=>e?d.width:d.height,applyPosition(d,u,m,p,g,f){d.style.position="absolute",e?(d.style.top=`${u*f}px`,d.style.left=`${m*f}px`,d.style.height=`${p*f}px`,d.style.width=`${g*f}px`):(d.style.left=`${u*f}px`,d.style.top=`${m*f}px`,d.style.width=`${p*f}px`,d.style.height=`${g*f}px`)},toRect(d,u,m,p){return e?new DOMRect(u,d,p,m):new DOMRect(d,u,m,p)}}}function Or(i){return parseInt(i.getComputedStyle(i.document.documentElement).getPropertyValue("column-count"))}function Pp(i){let e=getComputedStyle(i),t=parseFloat(e.paddingTop||"0"),o=parseFloat(e.paddingBottom||"0");return i.clientHeight-t-o}function Ar(i){let e=Or(i);if(!e)return!1;let t=i.document.querySelectorAll("div[id^='readium-virtual-page']");for(let c of t)c.remove();let o=t.length,n=i.document.scrollingElement.scrollWidth,r=i.visualViewport.width,a=Math.round(n/r*e)%e,s=e===1||a===0?0:e-a;if(s>0)for(let c=0;c<s;c++){let l=i.document.createElement("div");l.setAttribute("id",`readium-virtual-page-${c}`),l.dataset.readium="true",CSS.supports("break-before","column")?l.style.breakBefore="column":(CSS.supports("break-inside","avoid-column")&&(l.style.breakInside="avoid-column"),l.style.height=Pp(i.document.documentElement)+"px"),l.innerHTML="&#8203;",i.document.body.appendChild(l)}return o!==s}function Si(i){let e=i.document.createElement("style");e.appendChild(i.document.createTextNode("*{}")),i.document.body.appendChild(e),i.document.body.removeChild(e)}var Ep=new Set(["backgroundColor","textColor","linkColor","visitedColor","primaryColor","secondaryColor","selectionBackgroundColor","selectionTextColor","blendFilter","darkenFilter","invertFilter","invertGaiji"]),Oc=/--(?:USER|RS)__([\w-]+)/g;function Ac(i,e){let t=i??"",o=e??"",n=new Set;for(let r of t.matchAll(Oc))n.add(r[1]);for(let r of o.matchAll(Oc))n.add(r[1]);for(let r of n)if(!Ep.has(r))return!0;return!1}function Zi(i){let e={},t=i.document.documentElement.style;for(let o in i.document.documentElement.style)Object.hasOwn(t,o)&&!Number.isNaN(Number.parseInt(o))&&(e[t[o]]=t.getPropertyValue(t[o]));return e}function Vo(i,e){let t=Zi(i);Object.keys(t).forEach(o=>{e.hasOwnProperty(o)||Wt(i,o)}),Object.entries(e).forEach(([o,n])=>{t[o]!==n&&wt(i,o,n)})}function Mr(i,e){return i.document.documentElement.style.getPropertyValue(e)}function wt(i,e,t){i.document.documentElement.style.setProperty(e,t)}function Wt(i,e){i.document.documentElement.style.removeProperty(e)}function Mc(i){return i<.5?2*i*i:-1+(4-2*i)*i}function Nc(i){return i.split("").reverse().join("")}function Tp(i,e,t){let o=Nc(e);return t.map(n=>{let r=Math.max(0,n.end-e.length-n.errors),a=Nc(i.slice(r,n.end));return{start:Uc(a,o,n.errors).reduce((s,c)=>n.end-c.end<s?n.end-c.end:s,n.end),end:n.end,errors:n.errors}})}function Nr(i){return(i|-i)>>31&1}function Ic(i,e,t,o){let n=i.P[t],r=i.M[t],a=o>>>31,s=e[t]|a,c=s|r,l=(s&n)+n^n|s,h=r|~(l|n),d=n&l,u=Nr(h&i.lastRowMask[t])-Nr(d&i.lastRowMask[t]);return h<<=1,d<<=1,d|=a,h|=Nr(o)-a,n=d|~(c|h),r=h&c,i.P[t]=n,i.M[t]=r,u}function Uc(i,e,t){if(e.length===0)return[];t=Math.min(t,e.length);let o=[],n=32,r=Math.ceil(e.length/n)-1,a={P:new Uint32Array(r+1),M:new Uint32Array(r+1),lastRowMask:new Uint32Array(r+1)};a.lastRowMask.fill(1<<31),a.lastRowMask[r]=1<<(e.length-1)%n;let s=new Uint32Array(r+1),c=new Map,l=[];for(let u=0;u<256;u++)l.push(s);for(let u=0;u<e.length;u+=1){let m=e.charCodeAt(u);if(c.has(m))continue;let p=new Uint32Array(r+1);c.set(m,p),m<l.length&&(l[m]=p);for(let g=0;g<=r;g+=1){p[g]=0;for(let f=0;f<n;f+=1){let y=g*n+f;y>=e.length||e.charCodeAt(y)===m&&(p[g]|=1<<f)}}}let h=Math.max(0,Math.ceil(t/n)-1),d=new Uint32Array(r+1);for(let u=0;u<=h;u+=1)d[u]=(u+1)*n;d[r]=e.length;for(let u=0;u<=h;u+=1)a.P[u]=-1,a.M[u]=0;for(let u=0;u<i.length;u+=1){let m=i.charCodeAt(u),p;m<l.length?p=l[m]:(p=c.get(m),typeof p>"u"&&(p=s));let g=0;for(let f=0;f<=h;f+=1)g=Ic(a,p,f,g),d[f]+=g;if(d[h]-g<=t&&h<r&&(p[h+1]&1||g<0)){h+=1,a.P[h]=-1,a.M[h]=0;let f;if(h===r){let y=e.length%n;f=y===0?n:y}else f=n;d[h]=d[h-1]+f-g+Ic(a,p,h,g)}else for(;h>0&&d[h]>=t+n;)h-=1;h===r&&d[h]<=t&&(d[h]<t&&o.splice(0,o.length),o.push({start:-1,end:u+1,errors:d[h]}),t=d[h])}return o}function Dc(i,e,t){let o=Uc(i,e,t);return Tp(i,e,o)}function Wc(i,e,t){let o=0,n=[];for(;o!==-1;)o=i.indexOf(e,o),o!==-1&&(n.push({start:o,end:o+e.length,errors:0}),o+=1);return n.length>0?n:Dc(i,e,t)}function Hc(i,e){return e.length===0||i.length===0?0:1-Wc(i,e,e.length)[0].errors/e.length}function Bc(i,e,t={}){if(e.length===0)return null;let o=Math.min(256,e.length/2),n=Wc(i,e,o);if(n.length===0)return null;let r=s=>{let c=1-s.errors/e.length,l=t.prefix?Hc(i.slice(Math.max(0,s.start-t.prefix.length),s.start),t.prefix):1,h=t.suffix?Hc(i.slice(s.end,s.end+t.suffix.length),t.suffix):1,d=1;return typeof t.hint=="number"&&(d=1-Math.abs(s.start-t.hint)/i.length),(50*c+20*l+20*h+2*d)/92},a=n.map(s=>({start:s.start,end:s.end,score:r(s)}));return a.sort((s,c)=>c.score-s.score),a[0]}function Ir(i,e,t){let o=t===1?e:e-1;if(i.charAt(o).trim()!=="")return e;let n,r;if(t===2?(n=i.substring(0,e),r=n.trimEnd()):(n=i.substring(e),r=n.trimStart()),!r.length)return-1;let a=n.length-r.length;return t===2?e-a:e+a}function jc(i,e){let t=i.commonAncestorContainer.ownerDocument.createNodeIterator(i.commonAncestorContainer,NodeFilter.SHOW_TEXT),o=e===1?i.startContainer:i.endContainer,n=e===1?i.endContainer:i.startContainer,r=t.nextNode();for(;r&&r!==o;)r=t.nextNode();e===2&&(r=t.previousNode());let a=-1,s=()=>{if(r=e===1?t.nextNode():t.previousNode(),r){let c=r.textContent,l=e===1?0:c.length;a=Ir(c,l,e)}};for(;r&&a===-1&&r!==n;)s();if(r&&a>=0)return{node:r,offset:a};throw new RangeError("No text nodes with non-whitespace text found in range")}function Gc(i){if(!i.toString().trim().length)throw new RangeError("Range contains no non-whitespace text");if(i.startContainer.nodeType!==Node.TEXT_NODE)throw new RangeError("Range startContainer is not a text node");if(i.endContainer.nodeType!==Node.TEXT_NODE)throw new RangeError("Range endContainer is not a text node");let e=i.cloneRange(),t=!1,o=!1,n={start:Ir(i.startContainer.textContent,i.startOffset,1),end:Ir(i.endContainer.textContent,i.endOffset,2)};if(n.start>=0&&(e.setStart(i.startContainer,n.start),t=!0),n.end>0&&(e.setEnd(i.endContainer,n.end),o=!0),t&&o)return e;if(!t){let{node:r,offset:a}=jc(e,1);r&&a>=0&&e.setStart(r,a)}if(!o){let{node:r,offset:a}=jc(e,2);r&&a>0&&e.setEnd(r,a)}return e}function Kc(i){switch(i.nodeType){case Node.ELEMENT_NODE:case Node.TEXT_NODE:return i.textContent?.length??0;default:return 0}}function Vc(i){let e=i.previousSibling,t=0;for(;e;)t+=Kc(e),e=e.previousSibling;return t}function Yc(i,...e){let t=e.shift(),o=i.ownerDocument.createNodeIterator(i,NodeFilter.SHOW_TEXT),n=[],r=o.nextNode(),a,s=0;for(;t!==void 0&&r;)a=r,s+a.data.length>t?(n.push({node:a,offset:t-s}),t=e.shift()):(r=o.nextNode(),s+=a.data.length);for(;t!==void 0&&a&&s===t;)n.push({node:a,offset:a.data.length}),t=e.shift();if(t!==void 0)throw new RangeError("Offset exceeds text length");return n}var bi=class i{constructor(e,t){if(t<0)throw new Error("Offset is invalid");this.element=e,this.offset=t}relativeTo(e){if(!e.contains(this.element))throw new Error("Parent is not an ancestor of current element");let t=this.element,o=this.offset;for(;t!==e;)o+=Vc(t),t=t.parentElement;return new i(t,o)}resolve(e={}){try{return Yc(this.element,this.offset)[0]}catch(t){if(this.offset===0&&e.direction!==void 0){let o=document.createTreeWalker(this.element.getRootNode(),NodeFilter.SHOW_TEXT);o.currentNode=this.element;let n=e.direction===1,r=n?o.nextNode():o.previousNode();if(!r)throw t;return{node:r,offset:n?0:r.data.length}}else throw t}}static fromCharOffset(e,t){switch(e.nodeType){case Node.TEXT_NODE:return i.fromPoint(e,t);case Node.ELEMENT_NODE:return new i(e,t);default:throw new Error("Node is not an element or text node")}}static fromPoint(e,t){switch(e.nodeType){case Node.TEXT_NODE:{if(t<0||t>e.data.length)throw new Error("Text node offset is out of range");if(!e.parentElement)throw new Error("Text node has no parent");let o=Vc(e)+t;return new i(e.parentElement,o)}case Node.ELEMENT_NODE:{if(t<0||t>e.childNodes.length)throw new Error("Child node offset is out of range");let o=0;for(let n=0;n<t;n++)o+=Kc(e.childNodes[n]);return new i(e,o)}default:throw new Error("Point is not in an element or text node")}}},_i=class i{constructor(e,t){this.start=e,this.end=t}relativeTo(e){return new i(this.start.relativeTo(e),this.end.relativeTo(e))}toRange(){let e,t;this.start.element===this.end.element&&this.start.offset<=this.end.offset?[e,t]=Yc(this.start.element,this.start.offset,this.end.offset):(e=this.start.resolve({direction:1}),t=this.end.resolve({direction:2}));let o=new Range;return o.setStart(e.node,e.offset),o.setEnd(t.node,t.offset),o}static fromRange(e){let t=bi.fromPoint(e.startContainer,e.startOffset),o=bi.fromPoint(e.endContainer,e.endOffset);return new i(t,o)}static fromOffsets(e,t,o){return new i(new bi(e,t),new bi(e,o))}static trimmedRange(e){return Gc(i.fromRange(e).toRange())}};var Ur=class i{constructor(e,t,o){this.root=e,this.start=t,this.end=o}static fromRange(e,t){let o=_i.fromRange(t).relativeTo(e);return new i(e,o.start.offset,o.end.offset)}static fromSelector(e,t){return new i(e,t.start,t.end)}toSelector(){return{type:"TextPositionSelector",start:this.start,end:this.end}}toRange(){return _i.fromOffsets(this.root,this.start,this.end).toRange()}},Ko=class i{constructor(e,t,o={}){this.root=e,this.exact=t,this.context=o}static fromRange(e,t){let o=e.textContent,n=_i.fromRange(t).relativeTo(e),r=n.start.offset,a=n.end.offset,s=32;return new i(e,o.slice(r,a),{prefix:o.slice(Math.max(0,r-s),r),suffix:o.slice(a,Math.min(o.length,a+s))})}static fromSelector(e,t){let{prefix:o,suffix:n}=t;return new i(e,t.exact,{prefix:o,suffix:n})}toSelector(){return{type:"TextQuoteSelector",exact:this.exact,prefix:this.context.prefix,suffix:this.context.suffix}}toRange(e={}){return this.toPositionAnchor(e).toRange()}toPositionAnchor(e={}){let t=this.root.textContent,o=Bc(t,this.exact,{...this.context,hint:e.hint});if(!o)throw new Error("Quote not found");return new Ur(this.root,o.start,o.end)}};function Fp(i){let e=i.tagName.toUpperCase();return e==="IMG"||e==="VIDEO"||e==="AUDIO"||e==="IFRAME"||e==="OBJECT"||e==="EMBED"||e==="CANVAS"}function it(i,e){try{let t=e.locations,o=e.text;if(o&&o.highlight){let n;t&&bt(t)&&(n=i.querySelector(bt(t))),n||(n=i.body);let r=new Ko(n,o.highlight,{prefix:o.before,suffix:o.after});try{return r.toRange()}catch{return console.warn("Quote not found:",r),null}}if(t){let n=null;if(!n&&bt(t)&&(n=i.querySelector(bt(t))),!n&&t.fragments){for(let r of t.fragments)if(n=i.getElementById(r),n)break}if(n){let r=i.createRange();return n.childNodes.length===0||Fp(n)?(r.selectNode(n),r):(r.setStartBefore(n),r.setEndAfter(n),r)}}}catch(t){console.error(t)}return null}function H(i){let e=i.getSelection();e&&e.removeAllRanges()}var zp=["a","area","audio","button","canvas","details","input","label","option","select","submit","textarea","video"],Lp=["dialog","radiogroup","radio","menu","menuitem"];function Qi(i){return Op(i)?null:Dr(i)?i:i.parentElement?Qi(i.parentElement):null}function Op(i){return i?i.closest("[inert]")!==null||i.hasAttribute("disabled"):!0}function Dr(i){return i?i.role&&Lp.includes(i.role)?!0:i.tagName.toLowerCase()==="iframe"?!1:i.tabIndex>=0?!0:zp.includes(i.nodeName.toLowerCase())||i.hasAttribute("contenteditable")&&i.getAttribute("contenteditable")?.toLowerCase()!=="false":!1}function xt(i,e){let t=Xc(i,i.document.body,e),o=i._readium_cssSelectorGenerator.getCssSelector(t,{selectors:["tag","id","class","nthchild","nthoftype","attribute"]});return new B({href:"#",type:"application/xhtml+xml",locations:new oe({otherLocations:new Map([["cssSelector",o]])}),text:new ge({highlight:t.textContent||void 0})})}function Xc(i,e,t){for(var o=0;o<e.children.length;o++){let n=e.children[o];if(!Np(n)&&Ap(i,n,t))return Mp(i,n)?n:Xc(i,n,t)}return e}function Ap(i,e,t){if(e===document.body||e===document.documentElement)return!0;if(!document||!document.documentElement||!document.body)return!1;let o=e.getBoundingClientRect();return t?o.bottom>0&&o.top<i.innerHeight:o.right>0&&o.left<i.innerWidth}function Mp(i,e){let t=e.getBoundingClientRect();return t.top>=0&&t.left>=0&&t.bottom<=i.innerHeight&&t.right<=i.innerWidth}function Np(i){let e=getComputedStyle(i);if(e){let t=e.getPropertyValue("display");if(t!="block"&&t!="list-item"||e.getPropertyValue("opacity")==="0")return!0}return!1}var qc={maxVelocity:200,minVariance:.01,historySize:20,minDirectionChanges:.2,maxConsistentScrolls:15},vi={maxVelocity:200,minVariance:1e-5,historySize:100,minDirectionChanges:.1,maxConsistentScrolls:20},Yo={maxSelectionsPerSecond:500,minVariance:50,historySize:20},$c={enabled:!0,maxSelectionPercent:.1,minThreshold:100,absoluteMaxChars:5e3,historySize:20};var ot=class{constructor(e={}){this.history=[],this.consistentScrollCount=0,this.options={...qc,...e}}analyze(e,t,o){if(o<=0)return!1;let n=Math.abs(t)/o,r=Date.now();if(this.history.push({timestamp:r,direction:e,velocity:n,distance:Math.abs(t)}),this.history=this.history.filter(p=>r-p.timestamp<2e3).slice(-(this.options.historySize||20)),this.history.length<3)return!1;if(n>this.options.maxVelocity)return this.resetAfterDetection(),!0;let a=this.history.map(p=>p.velocity),s=this.history.map(p=>p.distance),c=a.reduce((p,g)=>p+g,0)/a.length,l=s.reduce((p,g)=>p+g,0)/s.length,h=a.reduce((p,g)=>p+Math.pow(g-c,2),0)/a.length,d=s.reduce((p,g)=>p+Math.pow(g-l,2),0)/s.length;if(h<this.options.minVariance&&d<l*.1){if(this.consistentScrollCount++,this.consistentScrollCount>=(this.options.maxConsistentScrolls||10))return this.resetAfterDetection(),!0}else this.consistentScrollCount=Math.max(0,this.consistentScrollCount-1);let u=0,m=this.history[0].direction;for(let p=1;p<this.history.length;p++)this.history[p].direction!==m&&(u++,m=this.history[p].direction);return u/this.history.length>(this.options.minDirectionChanges||.3)?(this.resetAfterDetection(),!0):!1}resetAfterDetection(){this.history=this.history.slice(-3),this.consistentScrollCount=0}clear(){this.history=[],this.consistentScrollCount=0}};var Jc="readium-column-snapper-style",Ip=200,Zc=class xe extends ue{constructor(){super(...arguments),this.isSnapProtectionEnabled=!1,this.patternAnalyzer=null,this.lastTurnTime=0,this.rtl=!1,this.shakeTimeout=0,this.snappingCancelled=!1,this.alreadyScrollLeft=0,this.overscroll=0,this.cachedScrollWidth=0,this.touchState=0,this.startingX=void 0,this.endingX=void 0,this.onTouchStarter=this.onTouchStart.bind(this),this.onTouchEnder=this.onTouchEnd.bind(this),this.onWidthChanger=this.onWidthChange.bind(this),this.onTouchMover=this.onTouchMove.bind(this)}doc(){return this.wnd.document.scrollingElement}scrollOffset(){let e=this.doc().scrollLeft;return e!==0?e:this.alreadyScrollLeft}snapOffset(e){let t=e+(this.rtl?-1:1);return t-t%this.wnd.innerWidth}snapNormOffset(e){let t=e+1;return t-t%this.wnd.innerWidth}normScroll(){let e=this.doc().scrollLeft||this.alreadyScrollLeft;return this.rtl?Math.abs(e):Math.max(0,this.wnd.scrollX>0?this.wnd.scrollX:e)}hasScrolledPast(e){let t=e.getBoundingClientRect();return this.rtl?t.left>=this.wnd.innerWidth:t.right<=0}currentTimelineFragment(){if(this.timelineEntries.size===0)return;let e=this.wnd.innerWidth,t;for(let o of this.sortedFragmentIds){let n=this.timelineEntries.get(o).getBoundingClientRect();if(this.rtl?n.right>0:n.left<e)t=o;else break}return t}sortedVisibleFragmentIds(){let e=this.wnd.innerWidth;return this.sortedFragmentIds.filter(t=>{let o=this.timelineEntries.get(t).getBoundingClientRect();return this.rtl?o.left<e&&o.right>0:o.right>0&&o.left<e})}reportProgress(e){let t=this.cachedScrollWidth,o=this.wnd.innerWidth,n=this.normScroll(),r=Math.max(1,t-o),a=Math.max(0,Math.min(1,n/r)),s=Math.max(0,Math.min(1,(n+o)/t));this.comms.send("progress",{start:a,end:s,fragmentId:e!==void 0?e:this.currentTimelineFragment(),visibleFragmentIds:this.sortedVisibleFragmentIds()})}shake(){if(this.overscroll!==0||this.shakeTimeout!==0)return;let e=this.doc(),t=this.normScroll()<5,o=this.rtl?t?"readium-bounce-r":"readium-bounce-l":"readium-bounce-r";e.classList.add(o);let n=this.scrollOffset();this.shakeTimeout=this.wnd.setTimeout(()=>{e.classList.remove(o),this.shakeTimeout=0,this.doc().scrollLeft=n},150)}takeOverSnap(){this.snappingCancelled=!0,this.clearTouches();let e=this.doc();this.overscroll=e.style.transform?.length>12?parseFloat(e.style.transform.slice(12).split("px")[0]):0}snapCurrentOffset(e=!1,t=!1){let o=this.doc(),n=Or(this.wnd),r=this.cachedScrollWidth-this.wnd.innerWidth,a=Math.min(Math.max(0,this.normScroll()),r),s=this.dragOffset(),c=this.rtl?-s:s,l=this.wnd.innerWidth/3*(c>0?2:1),h=Math.min(r,Math.max(0,this.snapNormOffset(a+l))),d=this.rtl?-h:h,u=this.rtl?-a:a,m=d>u?"right":"left";if(this.checkSuspiciousSnap(m,Math.abs(d-u)),e&&d!==u){this.snappingCancelled=!1;let p=(w,x,C,T)=>C>T?x:w+(x-w)*Mc(C/T),g=Ip*n,f,y=w=>{if(this.snappingCancelled)return;f||(f=w);let x=w-f,C=p(this.overscroll,0,x,g),T=p(u,d,x,g);o.scrollLeft=T,this.overscroll!==0&&(o.style.transform=`translate3d(${-C}px, 0px, 0px)`),x<g?this.wnd.requestAnimationFrame(y):(this.clearTouches(),o.style.removeProperty("transform"),o.scrollLeft=d,t||this.reportProgress())};this.wnd.requestAnimationFrame(y)}else o.style.removeProperty("transform"),this.wnd.requestAnimationFrame(()=>{o.scrollLeft=d,this.clearTouches(),t||this.reportProgress()})}dragOffset(){return(this.startingX??0)-(this.endingX??0)}clearTouches(){this.startingX=void 0,this.endingX=void 0,this.overscroll=0}onTouchStart(e){switch(e.stopPropagation(),this.takeOverSnap(),e.touches.length){case 1:break;case 2:this.onTouchEnd(e);return;default:{this.onTouchEnd(e),this.comms.send("tap_more",e.touches.length);return}}this.startingX=e.touches[0].clientX,this.alreadyScrollLeft=this.doc().scrollLeft,this.touchState=1}onTouchEnd(e){if(this.touchState===2){let t=this.dragOffset(),o=this.normScroll(),n=this.cachedScrollWidth-this.wnd.innerWidth,r=this.rtl?-t:t;this.cachedScrollWidth<=this.wnd.innerWidth?(this.reportProgress(),r>5&&this.comms.send("no_more",void 0),r<-5&&this.comms.send("no_less",void 0)):o<5&&r<5?(this.alreadyScrollLeft=0,this.comms.send("no_less",void 0)):n-o<5&&r>5&&(this.alreadyScrollLeft=this.rtl?-n:n,this.comms.send("no_more",void 0)),this.snapCurrentOffset(!0),this.comms.send("swipe",t)}this.touchState=0}onWidthChange(){this.cachedScrollWidth=this.doc().scrollWidth,this.comms.ready&&this.snapCurrentOffset()}onTouchMove(e){if(this.touchState===0)return;this.touchState===1&&(this.touchState=2,H(this.wnd)),this.endingX=e.touches[0].clientX;let t=this.dragOffset(),o=this.alreadyScrollLeft+t,n=this.rtl?-(this.cachedScrollWidth-this.wnd.innerWidth):0,r=this.rtl?0:this.cachedScrollWidth-this.wnd.innerWidth;o<n?(this.overscroll=o,this.doc().style.transform=`translate3d(${-this.overscroll}px, 0px, 0px)`):o>r?(this.overscroll=o,this.doc().style.transform=`translate3d(${-o}px, 0px, 0px)`):(this.overscroll=0,this.doc().style.removeProperty("transform"),this.doc().scrollLeft=o)}enableSnapProtection(){this.patternAnalyzer||(this.patternAnalyzer=new ot({maxVelocity:this.wnd.innerWidth,minVariance:.1,historySize:5,maxConsistentScrolls:3,minDirectionChanges:.3}),this.isSnapProtectionEnabled=!0,this.comms?.log("Snap protection enabled"))}checkSuspiciousSnap(e,t){if(!this.isSnapProtectionEnabled||!this.patternAnalyzer)return;let o=Date.now(),n=o-(this.lastTurnTime||o);this.lastTurnTime=o,this.patternAnalyzer.analyze(e,t,n)&&this.comms?.send("content_protection",{type:"suspicious_snapping",timestamp:Date.now(),event:null})}mount(e,t){if(this.wnd=e,this.comms=t,this.rtl=Lc(e),!super.mount(e,t))return!1;e.navigator.epubReadingSystem&&(e.navigator.epubReadingSystem.layoutStyle="paginated");let o=e.document.createElement("style");o.dataset.readium="true",o.id=Jc,o.textContent=`
        @keyframes readium-bounce-l-animation {
            0%, 100% {transform: translate3d(0, 0, 0);}
            50% {transform: translate3d(-50px, 0, 0);}
        }

        @keyframes readium-bounce-r-animation {
            0%, 100% {transform: translate3d(0, 0, 0);}
            50% {transform: translate3d(50px, 0, 0);}
        }

        .readium-bounce-l {
            animation: readium-bounce-l-animation 150ms ease-out 1;
        }

        .readium-bounce-r {
            animation: readium-bounce-r-animation 150ms ease-out 1;
        }

        html {
            overflow: hidden;
        }

        body {
            -ms-overflow-style: none; /* for Internet Explorer, Edge */
        }

        * {
            scrollbar-width: none; /* for Firefox */
        }

        body::-webkit-scrollbar {
            display: none; /* for Chrome, Safari, and Opera */
        }
        `,e.document.head.appendChild(o),this.resizeObserver=new ResizeObserver(()=>{e.requestAnimationFrame(()=>{e&&Ar(e)}),this.onWidthChange()}),this.resizeObserver.observe(e.document.body),this.mutationObserver=new MutationObserver(a=>{for(let s of a)if(s.target===this.wnd.document.documentElement){let c=s.oldValue,l=s.target.getAttribute("style"),h=/transform\s*:\s*([^;]+)/,d=c?.match(h),u=l?.match(h);(!d&&!u&&Ac(c,l)||d&&!u||d&&u&&d[1]!==u[1])&&(e.requestAnimationFrame(()=>{e&&Ar(e)}),this.onWidthChange())}else e.requestAnimationFrame(()=>this.cachedScrollWidth=this.doc().scrollWidth)}),e.frameElement&&this.mutationObserver.observe(e.frameElement,{attributes:!0,attributeFilter:["style"]}),this.mutationObserver.observe(e.document,{attributes:!0,attributeFilter:["style"]}),this.mutationObserver.observe(e.document.documentElement,{attributes:!0,attributeFilter:["style"]}),t.register("scroll_protection",xe.moduleName,(a,s)=>{this.enableSnapProtection(),s(!0)});let n=a=>{let s=this.doc().scrollLeft;return this.doc().scrollLeft=this.snapOffset(a),s!==this.doc().scrollLeft},r=a=>{let s=this.doc().scrollLeft,c=this.snapNormOffset(Math.max(0,Math.min(this.cachedScrollWidth-e.innerWidth,a)));return this.doc().scrollLeft=-c,s!==this.doc().scrollLeft};return e.addEventListener("orientationchange",this.onWidthChanger),e.addEventListener("resize",this.onWidthChanger),e.requestAnimationFrame(()=>this.cachedScrollWidth=this.doc().scrollWidth),t.register("go_progression",xe.moduleName,(a,s)=>{let c=a;if(c<0||c>1){t.send("error",{message:"go_progression must be given a position from 0.0 to 1.0"}),s(!1);return}this.wnd.requestAnimationFrame(()=>{this.cachedScrollWidth=this.doc().scrollWidth;let l=(this.cachedScrollWidth-e.innerWidth)*c;this.rtl?this.doc().scrollLeft=-this.snapNormOffset(l):this.doc().scrollLeft=this.snapOffset(l),this.reportProgress(),H(this.wnd),s(!0)})}),t.register("go_id",xe.moduleName,(a,s)=>{let c=e.document.getElementById(a);if(!c){s(!1);return}this.wnd.requestAnimationFrame(()=>{this.rtl?this.doc().scrollLeft=-this.snapNormOffset(c.getBoundingClientRect().left+e.scrollX):this.doc().scrollLeft=this.snapOffset(c.getBoundingClientRect().left+e.scrollX);let l=a;this.reportProgress(this.timelineEntries.has(l)?l:this.nearestPrecedingTimelineEntry(c)),H(this.wnd),s(!0)})}),t.register("go_text",xe.moduleName,(a,s)=>{let c;Array.isArray(a)&&(a.length>1&&(c=a[1]),a=a[0]);let l=ge.deserialize(a),h=it(this.wnd.document,new B({href:e.location.href,type:"text/html",text:l,locations:c?new oe({otherLocations:new Map([["cssSelector",c]])}):void 0}));if(!h){s(!1);return}this.wnd.requestAnimationFrame(()=>{this.rtl?this.doc().scrollLeft=-this.snapNormOffset(e.innerWidth-h.getBoundingClientRect().right-e.scrollX):this.doc().scrollLeft=this.snapOffset(h.getBoundingClientRect().left+e.scrollX),this.reportProgress(this.nearestPrecedingTimelineEntry(h.startContainer)),H(this.wnd),s(!0)})}),t.register("go_end",xe.moduleName,(a,s)=>{this.wnd.requestAnimationFrame(()=>{this.cachedScrollWidth=this.doc().scrollWidth;let c;if(this.rtl?c=-this.snapNormOffset(this.cachedScrollWidth-e.innerWidth):c=this.snapOffset(this.cachedScrollWidth),this.doc().scrollLeft===c)return s(!1);this.doc().scrollLeft=c,this.reportProgress(this.sortedFragmentIds[this.sortedFragmentIds.length-1]),H(this.wnd),s(!0)})}),t.register("go_start",xe.moduleName,(a,s)=>{this.wnd.requestAnimationFrame(()=>{if(this.doc().scrollLeft===0)return s(!1);this.doc().scrollLeft=0,this.reportProgress(this.firstFragmentIfReached()),H(this.wnd),s(!0)})}),t.register("go_prev",xe.moduleName,(a,s)=>{this.wnd.requestAnimationFrame(()=>{this.cachedScrollWidth=this.doc().scrollWidth;let c;this.rtl?c=r(this.normScroll()-e.innerWidth):c=n(e.scrollX-e.innerWidth),this.reportProgress(),c&&(H(this.wnd),this.checkSuspiciousSnap("left",this.wnd.innerWidth)),s(c)})}),t.register("go_next",xe.moduleName,(a,s)=>{this.wnd.requestAnimationFrame(()=>{this.cachedScrollWidth=this.doc().scrollWidth;let c;this.rtl?c=r(this.normScroll()+e.innerWidth):c=n(e.scrollX+e.innerWidth),this.reportProgress(),c&&(H(this.wnd),this.checkSuspiciousSnap("right",this.wnd.innerWidth)),s(c)})}),t.register("unfocus",xe.moduleName,(a,s)=>{this.snappingCancelled=!0,H(this.wnd),s(!0)}),t.register("shake",xe.moduleName,(a,s)=>{this.shake(),s(!0)}),t.register("focus",xe.moduleName,(a,s)=>{this.wnd.requestAnimationFrame(()=>{this.cachedScrollWidth=this.doc().scrollWidth,this.snapCurrentOffset(!1,!0),this.reportProgress(),s(!0)})}),t.register("first_visible_locator",xe.moduleName,(a,s)=>{let c=xt(e,!1);this.comms.send("first_visible_locator",c.serialize()),s(!0)}),t.register("timeline_entries",xe.moduleName,(a,s)=>{this.updateTimelineEntries(Array.isArray(a)?a:[],e),e.requestAnimationFrame(()=>this.reportProgress()),s(!0)}),e.document.addEventListener("touchstart",()=>{}),t.log("ColumnSnapper Mounted"),!0}unmount(e,t){return this.snappingCancelled=!0,t.unregisterAll(xe.moduleName),this.resizeObserver.disconnect(),this.mutationObserver.disconnect(),this.patternAnalyzer&&(this.patternAnalyzer.clear(),this.patternAnalyzer=null,this.isSnapProtectionEnabled=!1),e.removeEventListener("touchstart",this.onTouchStarter),e.removeEventListener("touchend",this.onTouchEnder),e.removeEventListener("touchmove",this.onTouchMover),e.removeEventListener("orientationchange",this.onWidthChanger),e.removeEventListener("resize",this.onWidthChanger),e.document.getElementById(Jc)?.remove(),this.timelineEntries.clear(),t.log("ColumnSnapper Unmounted"),super.unmount(e,t)}};Zc.moduleName="column_snapper";var Qc=Zc;var eh="readium-scroll-snapper-style",th=class Fe extends ue{constructor(){super(...arguments),this.patternAnalyzer=null,this.lastScrollTime=0,this.isScrollProtectionEnabled=!1,this.initialScrollHandled=!1,this.isScrolling=!1,this.lastScrollTop=0,this.isResizing=!1,this.resizeDebounce=null,this.handleScroll=e=>{if(this.comms.ready&&!this.isResizing){if(!this.initialScrollHandled){this.lastScrollTop=this.doc().scrollTop,this.initialScrollHandled=!0,this.reportProgress();return}this.isScrolling||(this.isScrolling=!0,this.wnd.requestAnimationFrame(()=>{this.reportProgress();let t=this.doc().scrollTop,o=t-this.lastScrollTop;if(this.lastScrollTop=t,this.isScrollProtectionEnabled&&Math.abs(o)>5){let n=Date.now(),r=n-(this.lastScrollTime||n);if(this.patternAnalyzer&&this.patternAnalyzer.analyze(o>0?"down":"up",Math.abs(o),r)){let a=e.target&&"tagName"in e.target?{tagName:e.target.tagName}:null;this.comms?.send("content_protection",{type:"suspicious_scrolling",timestamp:Date.now(),scrollDelta:o,scrollDirection:o>0?"down":"up",targetElement:a})}this.lastScrollTime=n}this.comms.send("scroll",o),this.isScrolling=!1}))}}}doc(){return this.wnd.document.scrollingElement}hasScrolledPast(e){let t=this.wnd.innerHeight/2;return e.getBoundingClientRect().top<=t+this.wnd.innerHeight*ue.CENTER_TOLERANCE}inCenterBand(e){let t=e.getBoundingClientRect(),o=this.wnd.innerHeight/2,n=this.wnd.innerHeight*ue.CENTER_TOLERANCE,r=o-n,a=o+n;return t.height===0?t.top<=a&&t.top>=r:Math.max(0,Math.min(t.bottom,a)-Math.max(t.top,r))/t.height>=ue.CENTER_TOLERANCE}fragmentStart(e){return e.getBoundingClientRect().top+this.doc().scrollTop}currentScrollExtent(){return{pos:this.doc().scrollTop,size:this.wnd.innerHeight}}reportProgress(e){if(!this.comms.ready)return;let t=Math.ceil(this.doc().scrollTop),o=this.doc().scrollHeight,n=this.wnd.innerHeight,r=Math.max(0,Math.min(1,t/o)),a=Math.max(0,Math.min(1,(t+n)/o));this.comms.send("progress",{start:r,end:a,fragmentId:e!==void 0?e:this.currentTimelineFragment(),visibleFragmentIds:this.sortedVisibleFragmentIds()})}enableScrollProtection(){this.patternAnalyzer||(this.patternAnalyzer=new ot(vi),this.isScrollProtectionEnabled=!0,this.comms?.log("Scroll protection enabled"))}mount(e,t){this.wnd=e,this.comms=t,this.initialScrollHandled=!1,this.lastScrollTop=0,this.isResizing=!1,this.resizeDebounce&&(this.wnd.clearTimeout(this.resizeDebounce),this.resizeDebounce=null),e.navigator.epubReadingSystem&&(e.navigator.epubReadingSystem.layoutStyle="scrolling");let o=e.document.createElement("style");return o.dataset.readium="true",o.id=eh,o.textContent=`
        * {
            scrollbar-width: none; /* for Firefox */
        }

        body::-webkit-scrollbar {
            display: none; /* for Chrome, Safari, and Opera */
        }
        `,e.document.head.appendChild(o),this.resizeObserver=new ResizeObserver(()=>{this.resizeDebounce&&this.wnd.clearTimeout(this.resizeDebounce),this.isResizing=!0,this.resizeDebounce=this.wnd.setTimeout(()=>{this.isResizing=!1,this.resizeDebounce=null,this.refreshFragmentStarts(),this.reportProgress()},50)}),this.resizeObserver.observe(e.document.body),e.addEventListener("scroll",this.handleScroll,{passive:!0}),t.register("force_webkit_recalc",Fe.moduleName,()=>{Si(this.wnd);let n=this.doc().scrollTop;n>1?this.doc().scrollTop=n-1:this.doc().scrollTop=n+1,this.doc().scrollTop=n}),t.register("go_progression",Fe.moduleName,(n,r)=>{let a=n;if(a<0||a>1){t.send("error",{message:"go_progression must be given a position from 0.0 to 1.0"}),r(!1);return}this.wnd.requestAnimationFrame(()=>{this.doc().scrollTop=this.doc().offsetHeight*a,this.reportProgress(this.fragmentFromGeometry()),H(this.wnd),r(!0)})}),t.register("go_id",Fe.moduleName,(n,r)=>{let a=e.document.getElementById(n);if(!a){r(!1);return}this.wnd.requestAnimationFrame(()=>{this.doc().scrollTop=a.getBoundingClientRect().top+e.scrollY-e.innerHeight/2;let s=n;this.reportProgress(this.timelineEntries.has(s)?s:this.nearestPrecedingTimelineEntry(a)),H(this.wnd),r(!0)})}),t.register("go_text",Fe.moduleName,(n,r)=>{let a;Array.isArray(n)&&(n.length>1&&(a=n[1]),n=n[0]);let s=ge.deserialize(n),c=it(this.wnd.document,new B({href:e.location.href,type:"text/html",text:s,locations:a?new oe({otherLocations:new Map([["cssSelector",a]])}):void 0}));if(!c){r(!1);return}this.wnd.requestAnimationFrame(()=>{this.doc().scrollTop=c.getBoundingClientRect().top+e.scrollY-e.innerHeight/2,this.reportProgress(this.nearestPrecedingTimelineEntry(c.startContainer)),H(this.wnd),r(!0)})}),t.register("go_start",Fe.moduleName,(n,r)=>{if(this.doc().scrollTop===0)return r(!1);this.doc().scrollTop=0,this.reportProgress(this.firstFragmentIfReached()),r(!0)}),t.register("go_end",Fe.moduleName,(n,r)=>{if(this.doc().scrollTop===this.doc().scrollHeight-this.doc().offsetHeight)return r(!1);this.doc().scrollTop=this.doc().scrollHeight-this.doc().offsetHeight,this.reportProgress(this.sortedFragmentIds[this.sortedFragmentIds.length-1]),r(!0)}),t.register("unfocus",Fe.moduleName,(n,r)=>{H(this.wnd),r(!0)}),t.register("scroll_protection",Fe.moduleName,(n,r)=>{this.enableScrollProtection(),r(!0)}),t.register(["go_next","go_prev"],Fe.moduleName,(n,r)=>r(!1)),t.register("focus",Fe.moduleName,(n,r)=>{this.reportProgress(),r(!0)}),t.register("first_visible_locator",Fe.moduleName,(n,r)=>{let a=xt(e,!0);this.comms.send("first_visible_locator",a.serialize()),r(!0)}),t.register("timeline_entries",Fe.moduleName,(n,r)=>{this.updateTimelineEntries(Array.isArray(n)?n:[],e),r(!0)}),t.log("ScrollSnapper Mounted"),!0}unmount(e,t){return t.unregisterAll(Fe.moduleName),this.resizeObserver.disconnect(),this.handleScroll&&e.removeEventListener("scroll",this.handleScroll),e.document.getElementById(eh)?.remove(),this.timelineEntries.clear(),this.cachedFragmentIds=[],this.sortedFragmentIds=[],this.cachedFragmentStarts.clear(),this.patternAnalyzer&&(this.patternAnalyzer.clear(),this.patternAnalyzer=null,this.isScrollProtectionEnabled=!1),t.log("ScrollSnapper Unmounted"),!0}};th.moduleName="scroll_snapper";var ih=th;var oh=class ze extends ue{constructor(){super(...arguments),this.patternAnalyzer=null,this.lastScrollTime=0,this.isScrollProtectionEnabled=!1,this.initialScrollHandled=!1,this.isScrolling=!1,this.lastScrollTop=0,this.isResizing=!1,this.resizeDebounce=null,this.handleScroll=e=>{if(this.comms.ready&&!this.isResizing){if(!this.initialScrollHandled){this.lastScrollTop=this.doc().scrollTop,this.initialScrollHandled=!0,this.reportProgress();return}this.isScrolling||(this.isScrolling=!0,this.wnd.requestAnimationFrame(()=>{this.reportProgress();let t=this.doc().scrollTop,o=t-this.lastScrollTop;if(this.lastScrollTop=t,this.isScrollProtectionEnabled&&Math.abs(o)>5){let n=Date.now(),r=n-(this.lastScrollTime||n);if(this.patternAnalyzer&&this.patternAnalyzer.analyze(o>0?"down":"up",Math.abs(o),r)){let a=e.target&&"tagName"in e.target?{tagName:e.target.tagName}:null;this.comms?.send("content_protection",{type:"suspicious_scrolling",timestamp:Date.now(),scrollDelta:o,scrollDirection:o>0?"down":"up",targetElement:a})}this.lastScrollTime=n}this.comms.send("scroll",o),this.isScrolling=!1}))}}}doc(){return this.wnd.document.scrollingElement}hasScrolledPast(e){let t=this.wnd.innerHeight/2;return e.getBoundingClientRect().top<=t+this.wnd.innerHeight*ue.CENTER_TOLERANCE}inCenterBand(e){let t=e.getBoundingClientRect(),o=this.wnd.innerHeight/2,n=this.wnd.innerHeight*ue.CENTER_TOLERANCE,r=o-n,a=o+n;return t.height===0?t.top<=a&&t.top>=r:Math.max(0,Math.min(t.bottom,a)-Math.max(t.top,r))/t.height>=ue.CENTER_TOLERANCE}fragmentStart(e){return e.getBoundingClientRect().top+this.doc().scrollTop}currentScrollExtent(){return{pos:this.doc().scrollTop,size:this.wnd.innerHeight}}reportProgress(e){if(!this.comms.ready)return;let t=Math.ceil(this.doc().scrollTop),o=this.doc().scrollHeight,n=this.wnd.innerHeight,r=Math.max(0,Math.min(1,t/o)),a=Math.max(0,Math.min(1,(t+n)/o));this.comms.send("progress",{start:r,end:a,fragmentId:e!==void 0?e:this.currentTimelineFragment(),visibleFragmentIds:this.sortedVisibleFragmentIds()})}enableScrollProtection(){this.patternAnalyzer||(this.patternAnalyzer=new ot(vi),this.isScrollProtectionEnabled=!0,this.comms?.log("Scroll protection enabled"))}mount(e,t){return this.wnd=e,this.comms=t,this.initialScrollHandled=!1,this.lastScrollTop=0,this.isResizing=!1,this.resizeDebounce&&(this.wnd.clearTimeout(this.resizeDebounce),this.resizeDebounce=null),this.resizeObserver=new ResizeObserver(()=>{this.resizeDebounce&&this.wnd.clearTimeout(this.resizeDebounce),this.isResizing=!0,this.resizeDebounce=this.wnd.setTimeout(()=>{this.isResizing=!1,this.resizeDebounce=null,this.refreshFragmentStarts(),this.reportProgress()},50)}),this.resizeObserver.observe(e.document.body),e.addEventListener("scroll",this.handleScroll,{passive:!0}),t.register("force_webkit_recalc",ze.moduleName,()=>{Si(this.wnd);let o=this.doc().scrollTop;o>1?this.doc().scrollTop=o-1:this.doc().scrollTop=o+1,this.doc().scrollTop=o}),t.register("go_progression",ze.moduleName,(o,n)=>{let r=o;if(r<0||r>1){t.send("error",{message:"go_progression must be given a position from 0.0 to 1.0"}),n(!1);return}this.wnd.requestAnimationFrame(()=>{this.doc().scrollTop=this.doc().offsetHeight*r,this.reportProgress(this.fragmentFromGeometry()),H(this.wnd),n(!0)})}),t.register("go_id",ze.moduleName,(o,n)=>{let r=e.document.getElementById(o);if(!r){n(!1);return}this.wnd.requestAnimationFrame(()=>{this.doc().scrollTop=r.getBoundingClientRect().top+e.scrollY-e.innerHeight/2;let a=o;this.reportProgress(this.timelineEntries.has(a)?a:this.nearestPrecedingTimelineEntry(r)),H(this.wnd),n(!0)})}),t.register("go_text",ze.moduleName,(o,n)=>{let r;Array.isArray(o)&&(o.length>1&&(r=o[1]),o=o[0]);let a=ge.deserialize(o),s=it(this.wnd.document,new B({href:e.location.href,type:"text/html",text:a,locations:r?new oe({otherLocations:new Map([["cssSelector",r]])}):void 0}));if(!s){n(!1);return}this.wnd.requestAnimationFrame(()=>{this.doc().scrollTop=s.getBoundingClientRect().top+e.scrollY-e.innerHeight/2,this.reportProgress(this.nearestPrecedingTimelineEntry(s.startContainer)),H(this.wnd),n(!0)})}),t.register("go_start",ze.moduleName,(o,n)=>{if(this.doc().scrollTop===0)return n(!1);this.doc().scrollTop=0,this.reportProgress(this.firstFragmentIfReached()),n(!0)}),t.register("go_end",ze.moduleName,(o,n)=>{if(this.doc().scrollTop===this.doc().scrollHeight-this.doc().offsetHeight)return n(!1);this.doc().scrollTop=this.doc().scrollHeight-this.doc().offsetHeight,this.reportProgress(this.sortedFragmentIds[this.sortedFragmentIds.length-1]),n(!0)}),t.register("unfocus",ze.moduleName,(o,n)=>{H(this.wnd),n(!0)}),t.register("scroll_protection",ze.moduleName,(o,n)=>{this.enableScrollProtection(),n(!0)}),t.register(["go_next","go_prev"],ze.moduleName,(o,n)=>n(!1)),t.register("focus",ze.moduleName,(o,n)=>{this.reportProgress(),n(!0)}),t.register("first_visible_locator",ze.moduleName,(o,n)=>{let r=xt(e,!0);t.send("first_visible_locator",r.serialize()),n(!0)}),t.register("timeline_entries",ze.moduleName,(o,n)=>{this.updateTimelineEntries(Array.isArray(o)?o:[],e),n(!0)}),t.log("WebPubSnapper Mounted"),!0}unmount(e,t){return t.unregisterAll(ze.moduleName),this.resizeObserver.disconnect(),this.handleScroll&&e.removeEventListener("scroll",this.handleScroll),this.patternAnalyzer&&(this.patternAnalyzer.clear(),this.patternAnalyzer=null,this.isScrollProtectionEnabled=!1),this.timelineEntries.clear(),this.cachedFragmentIds=[],this.sortedFragmentIds=[],this.cachedFragmentStarts.clear(),t.log("WebPubSnapper Unmounted"),!0}};oh.moduleName="webpub_snapper";var nh=oh;var Xo=class{constructor(e,t){this.window=e,this.copyHistory=[],this.lastSelectionLength=0,this.lastSelectionTime=0,this.options=t}cleanupOldHistory(e){this.copyHistory=this.copyHistory.filter(t=>e-t.timestamp<1e4),this.copyHistory.length>this.options.historySize&&(this.copyHistory=this.copyHistory.slice(-this.options.historySize))}isSuspiciousPattern(e){return this.copyHistory.length<3?!1:this.copyHistory.filter(t=>e-t.timestamp<2e3).length>=3?!0:this.copyHistory.slice().sort((t,o)=>t.timestamp-o.timestamp).every((t,o,n)=>o===0?!0:t.length>n[o-1].length*1.5)}shouldAllowCopy(e){if(!this.options.enabled)return!0;let t=this.window.getSelection();if(!t)return!0;let o=t.toString().length,n=this.window.document.body.innerText.length,r=Date.now();if(this.cleanupOldHistory(r),o<this.options.minThreshold)return this.copyHistory.push({timestamp:r,length:o,wasBlocked:!1}),!0;let a=r-this.lastSelectionTime<100&&o>this.lastSelectionLength*1.5,s=Math.min(n*this.options.maxSelectionPercent,this.options.absoluteMaxChars),c=this.isSuspiciousPattern(r),l=o>s||a||c;return this.copyHistory.push({timestamp:r,length:o,wasBlocked:l}),l?(e?.preventDefault(),!1):(this.lastSelectionLength=o,this.lastSelectionTime=r,!0)}destroy(){this.lastSelectionLength=0,this.lastSelectionTime=0,this.copyHistory=[],this.options.enabled=!1}};var qo=class{constructor(e=Yo){this.options=e,this.events=[],this.selectionStartTime=0,this.lastSelectionTime=0,this.lastSelectionPosition=0,this.selectionPatterns=[],this.lastSelectedText=""}analyze(e){if(!e)return this.clear(),!1;let t=e.toString();if(t.length===0)return this.clear(),!1;if(e.type!=="Range"||!e.rangeCount)return!1;let o=Date.now();if(t.length<=50||t===this.lastSelectedText)return!1;if(this.selectionStartTime===0)return this.selectionStartTime=o,this.lastSelectedText=t,!1;if(o-this.selectionStartTime<500)return!1;o-this.lastSelectionTime>1e3&&(this.lastSelectionTime=o),this.selectionStartTime===0&&(this.selectionStartTime=o),this.lastSelectedText=t;let n=this.analyzeSelectionPattern(e,o);return this.cleanup(o),n}analyzeSelectionPattern(e,t){if(!e.rangeCount)return!1;let o=e.getRangeAt(0),n=o.toString(),r=(t-this.selectionStartTime)/1e3;if(n.length/Math.max(1,r)>this.options.maxSelectionsPerSecond)return!0;let a=o.startOffset,s=Math.abs(a-this.lastSelectionPosition);return this.selectionPatterns.push(s),this.selectionPatterns.length>this.options.historySize&&(this.selectionPatterns.shift(),this.calculateVariance(this.selectionPatterns)<this.options.minVariance)?!0:(this.lastSelectionPosition=a,!1)}calculateVariance(e){if(e.length===0)return 0;let t=e.reduce((o,n)=>o+n,0)/e.length;return e.reduce((o,n)=>o+Math.pow(n-t,2),0)/e.length}cleanup(e){this.events=this.events.filter(t=>e-t.timestamp<=1e3)}clear(){this.events=[],this.selectionStartTime=0,this.lastSelectionTime=0,this.lastSelectionPosition=0,this.selectionPatterns=[],this.lastSelectedText=""}};var Bt=class{match(e,t){for(let o of t)if(this.matchesCombo(e,o))return!0;return!1}matchesCombo(e,t){return e.keyCode===t.keyCode&&this.matchesModifier(e.ctrlKey,t.ctrl)&&this.matchesModifier(e.shiftKey,t.shift)&&this.matchesModifier(e.altKey,t.alt)&&this.matchesModifier(e.metaKey,t.meta)}matchesModifier(e,t){return t===void 0?!e:e===t}createKeyHandler(e,t){return o=>{this.match(o,e)&&(o.preventDefault(),o.stopPropagation(),t(o))}}createActivityEvent(e,t,o,n){let r,a;if(n){let s=n.getSelection(),c=s?.toString()||"",l=(c&&s?.rangeCount?s.getRangeAt(0)?.getClientRects():null)?.[0];l&&c&&(r={text:c,x:l.x,y:l.y,width:l.width,height:l.height});let h=n.document.activeElement;h&&h!==n.document.body&&(a=Qi(h)?.outerHTML)}return{type:t,timestamp:Date.now(),key:e.key,code:e.code,keyCode:e.keyCode,ctrlKey:e.ctrlKey,altKey:e.altKey,shiftKey:e.shiftKey,metaKey:e.metaKey,targetFrameSrc:o,selectedText:r,interactiveElement:a}}createKeyboardHandlers(e,t,o,n){let r=[];return t.forEach(a=>{r.push(...a.keyCombos.map(s=>({...s,handler:c=>{let l=a.type,h=this.createActivityEvent(c,l,e,n);o(h)}})))}),r}createUnifiedHandler(e,t,o,n){let r=this.createKeyboardHandlers(e,t,o,n);return a=>{if(a.isTrusted){for(let s of r)if(this.match(a,[s])){let c=s.suppressOnInteractiveElement;if(c){let l=(n?.document??document).activeElement;if(Array.isArray(c)?c.some(h=>l?.matches(h)):Dr(l))return}a.preventDefault(),a.stopPropagation(),s.handler(a);return}}}}};var rh=class eo extends Te{constructor(){super(...arguments),this.configApplied=!1,this.cleanupCallbacks=[],this.pointerMoved=!1,this.isContextMenuEnabled=!1,this.isDragAndDropEnabled=!1,this.isSelectionMonitoringEnabled=!1,this.isBulkCopyProtectionEnabled=!1,this.selectionAnalyzer=null,this.currentSelection=null,this.bulkCopyProtector=null,this.keyManager=new Bt,this.keyDownHandler=null,this.preventBulkCopy=e=>{if(!this.isBulkCopyProtectionEnabled||!this.bulkCopyProtector)return!0;if(!this.bulkCopyProtector.shouldAllowCopy(e)){e.preventDefault();let t=this.wnd.getSelection(),o=t?.toString()||"",n=(o?t?.getRangeAt(0)?.getClientRects():null)?.[0],r={type:"bulk_copy",timestamp:Date.now(),clipboardTypes:e.clipboardData?.types?[...e.clipboardData.types]:[],selectedText:n?{text:o,x:n.x,y:n.y,width:n.width,height:n.height}:void 0,selectionLength:o.length,targetFrameSrc:this.wnd.location.href};return this.comms?.send("content_protection",r),!1}return!0},this.handleSelection=e=>{if(!this.isSelectionMonitoringEnabled||!this.wnd||!this.selectionAnalyzer)return;let t=this.wnd.getSelection();if(t){if(this.currentSelection=t.toString(),this.selectionAnalyzer.analyze(t)&&this.currentSelection){let o=this.wnd.getSelection(),n=o?.toString()||"",r=(n&&o?.rangeCount?o.getRangeAt(0)?.getClientRects():null)?.[0],a={type:"suspicious_selection",timestamp:Date.now(),selectionLength:n.length,selectedText:{text:n,x:r?.x??0,y:r?.y??0,width:r?.width??0,height:r?.height??0},eventType:e?.type||"selectionchange",targetFrameSrc:this.wnd.location.href};this.comms?.send("content_protection",a)}}else this.currentSelection=null},this.onDragOver=e=>{this.isDragAndDropEnabled&&(e.preventDefault(),e.stopPropagation())},this.onDragStart=e=>{if(this.isDragAndDropEnabled){e.preventDefault();let t={type:"drag_detected",timestamp:Date.now(),dataTransferTypes:e.dataTransfer?.types?[...e.dataTransfer.types]:[],targetFrameSrc:this.wnd.location.href};return this.comms?.send("content_protection",t),!1}else return!0},this.onDrop=e=>{if(this.isDragAndDropEnabled){e.preventDefault();let t=e.dataTransfer,o={type:"drop_detected",timestamp:Date.now(),dataTransferTypes:t?.types?[...t.types]:[],fileCount:t?.files?.length||0,targetFrameSrc:this.wnd.location.href};return this.comms?.send("content_protection",o),!1}else return!0},this.onContext=e=>{if(this.isContextMenuEnabled){e.preventDefault();let t=this.wnd.getSelection(),o=t?.toString()||"",n=(o&&t?.rangeCount?t.getRangeAt(0)?.getClientRects():null)?.[0],r={timestamp:Date.now(),clientX:e.clientX,clientY:e.clientY,...n&&{selectedText:{text:o,x:n.x,y:n.y,width:n.width,height:n.height}},targetFrameSrc:this.wnd.location.href};this.comms?.send("context_menu",r)}},this.onPointerUp=this.onPointUp.bind(this),this.onPointerMove=this.onPointMove.bind(this),this.onPointerDown=this.onPointDown.bind(this),this.onClicker=this.onClick.bind(this)}addContextMenuPrevention(){this.isContextMenuEnabled||!this.wnd||(this.wnd.document.addEventListener("contextmenu",this.onContext),this.isContextMenuEnabled=!0)}removeContextMenuPrevention(){!this.isContextMenuEnabled||!this.wnd||(this.wnd.document.removeEventListener("contextmenu",this.onContext),this.isContextMenuEnabled=!1)}addDragAndDropPrevention(){this.isDragAndDropEnabled||!this.wnd||(this.wnd.document.addEventListener("dragstart",this.onDragStart),this.wnd.document.addEventListener("dragover",this.onDragOver),this.wnd.document.addEventListener("drop",this.onDrop),this.isDragAndDropEnabled=!0)}removeDragAndDropPrevention(){!this.isDragAndDropEnabled||!this.wnd||(this.wnd.document.removeEventListener("dragstart",this.onDragStart),this.wnd.document.removeEventListener("dragover",this.onDragOver),this.wnd.document.removeEventListener("drop",this.onDrop),this.isDragAndDropEnabled=!1)}enableKeyboardPeripherals(e=[]){this.disableKeyboardPeripherals();let t=o=>{this.comms?.send("keyboard_peripherals",o)};this.keyDownHandler=this.keyManager.createUnifiedHandler(this.wnd.location.href,e,t,this.wnd),this.wnd&&this.wnd.document.addEventListener("keydown",this.keyDownHandler,{capture:!0})}disableKeyboardPeripherals(){this.wnd&&this.keyDownHandler&&(this.wnd.document.removeEventListener("keydown",this.keyDownHandler,{capture:!0}),this.keyDownHandler=null)}addBulkCopyProtection(e={}){if(this.isBulkCopyProtectionEnabled||!this.wnd)return;let t=$c,o=e?{...t,...e}:t;this.bulkCopyProtector=new Xo(this.wnd,o),this.wnd.document.addEventListener("copy",this.preventBulkCopy,!0),this.wnd.document.addEventListener("cut",this.preventBulkCopy,!0),this.isBulkCopyProtectionEnabled=!0}removeBulkCopyProtection(){!this.isBulkCopyProtectionEnabled||!this.wnd||(this.wnd.document.removeEventListener("copy",this.preventBulkCopy,!0),this.wnd.document.removeEventListener("cut",this.preventBulkCopy,!0),this.bulkCopyProtector?.destroy(),this.bulkCopyProtector=null,this.isBulkCopyProtectionEnabled=!1)}addSelectionMonitoring(e){if(this.isSelectionMonitoringEnabled||!this.wnd)return;let t=e||Yo;this.selectionAnalyzer=new qo(t),this.wnd.document.addEventListener("selectionchange",this.handleSelection),this.isSelectionMonitoringEnabled=!0}removeSelectionMonitoring(){!this.isSelectionMonitoringEnabled||!this.wnd||(this.wnd.document.removeEventListener("selectionchange",this.handleSelection),this.selectionAnalyzer?.clear(),this.selectionAnalyzer=null,this.isSelectionMonitoringEnabled=!1)}onPointUp(e){let t=this.wnd.getSelection();if(t&&t.toString()?.length>0){let n=t.getRangeAt(0)?.getClientRects();if(!n||n.length===0)return;let r=n[0],a={text:t.toString(),x:r.x,y:r.y,width:r.width,height:r.height,targetFrameSrc:this.wnd?.location?.href};this.comms.send("text_selected",a)}if(this.pointerMoved){this.pointerMoved=!1;return}if(!t?.isCollapsed||!e.isPrimary)return;let o=this.wnd.devicePixelRatio;e.preventDefault(),this.comms.send(e.pointerType==="touch"?"tap":"click",{defaultPrevented:e.defaultPrevented,x:e.clientX*o,y:e.clientY*o,targetFrameSrc:this.wnd.location.href,targetElement:e.target.outerHTML,interactiveElement:Qi(e.target)?.outerHTML,cssSelector:this.wnd._readium_cssSelectorGenerator.getCssSelector(e.target)}),this.pointerMoved=!1}onPointMove(e){if(e.movementY!==void 0&&e.movementX!==void 0){(Math.abs(e.movementX)>1||Math.abs(e.movementY)>1)&&(this.pointerMoved=!0);return}this.pointerMoved=!0}onPointDown(){this.pointerMoved=!1}onClick(e){if(e.preventDefault(),!e.isTrusted){let t=new PointerEvent("pointerup",{isPrimary:!0,pointerType:"mouse",clientX:e.clientX,clientY:e.clientY});Object.defineProperty(t,"target",{writable:!1,value:e.target}),Object.defineProperty(t,"defaultPrevented",{writable:!1,value:e.defaultPrevented}),this.onPointUp(t)}}registerProtectionHandlers(){this.comms?.register("peripherals_protection",eo.moduleName,(e,t)=>{let o=e;if(!this.configApplied){if(this.configApplied=!0,o.monitorSelection){let n=typeof o.monitorSelection=="boolean"?void 0:o.monitorSelection;this.addSelectionMonitoring(n),this.comms?.log("Selection monitoring enabled")}typeof o.protectCopy=="object"?(this.addBulkCopyProtection({enabled:!0,...o.protectCopy}),this.comms?.log("Copy protection enabled (limited)")):o.protectCopy===!0&&(this.addBulkCopyProtection({enabled:!0,maxSelectionPercent:0,minThreshold:0,absoluteMaxChars:0}),this.comms?.log("Copy protection enabled")),o.disableContextMenu&&(this.addContextMenuPrevention(),this.comms?.log("Context menu protection enabled")),o.disableDragAndDrop&&(this.addDragAndDropPrevention(),this.comms?.log("Drag and drop protection enabled"))}t(!0)}),this.comms?.register("unfocus",eo.moduleName,(e,t)=>{this.disableKeyboardPeripherals(),t(!0)}),this.comms?.register("keyboard_peripherals",eo.moduleName,(e,t)=>{let o=e;o&&o.length>0&&(this.enableKeyboardPeripherals(o),this.comms?.log(`Keyboard peripherals enabled: ${o.map(n=>n.type).join(", ")}`)),t(!0)})}mount(e,t){return this.wnd=e,this.comms=t,this.registerProtectionHandlers(),e.document.addEventListener("pointerdown",this.onPointerDown),e.document.addEventListener("pointerup",this.onPointerUp),e.document.addEventListener("pointermove",this.onPointerMove),e.document.addEventListener("click",this.onClicker),t.log("Peripherals Mounted"),!0}unmount(e,t){return this.removeBulkCopyProtection(),this.removeSelectionMonitoring(),this.removeContextMenuPrevention(),this.removeDragAndDropPrevention(),this.disableKeyboardPeripherals(),this.cleanupCallbacks.forEach(o=>o()),this.cleanupCallbacks=[],e.document.removeEventListener("pointerdown",this.onPointerDown),e.document.removeEventListener("pointerup",this.onPointerUp),e.document.removeEventListener("pointermove",this.onPointerMove),e.document.removeEventListener("click",this.onClicker),t.unregisterAll(eo.moduleName),this.configApplied=!1,t.log("Peripherals Unmounted"),!0}};rh.moduleName="peripherals";var ah=rh;var sh=class Hr extends Te{constructor(){super(...arguments),this.mediaPlayingCount=0,this.allAnimations=new Set}wndOnErr(e){this.comms?.send("error",{message:e.message,filename:e.filename,lineno:e.lineno,colno:e.colno})}unblock(e){for(e._readium_blockEvents=!1;e._readium_blockedEvents?.length>0;){let t=e._readium_blockedEvents.shift();switch(t[0]){case 0:Reflect.apply(t[1],t[2],t[3]);break;case 1:let o=t[1],n=t[2];e.removeEventListener(o.type,e._readium_eventBlocker,!0);let r=new Event(o.type,{bubbles:o.bubbles,cancelable:o.cancelable});n?n.dispatchEvent(r):e.dispatchEvent(r);break}}}onMediaPlayEvent(){this.mediaPlayingCount++,this.comms?.send("media_play",this.mediaPlayingCount)}onMediaPauseEvent(){this.mediaPlayingCount>0&&this.mediaPlayingCount--,this.comms?.send("media_pause",this.mediaPlayingCount)}pauseAllMedia(e){let t=e.document.querySelectorAll("audio,video");for(let o=0;o<t.length;o++)t[o].pause()}mount(e,t){this.comms=t,e.addEventListener("error",this.wndOnErr,!1),Reflect.defineProperty(e.navigator,"epubReadingSystem",{value:{name:"readium-ts-toolkit",version:"2.6.3",hasFeature:(n,r="")=>{switch(n){case"dom-manipulation":return!0;case"layout-changes":return!0;case"touch-events":return!0;case"mouse-events":return!0;case"keyboard-events":return!0;case"spine-scripting":return!0;case"embedded-web-content":return!0;default:return!1}}},writable:!1}),"getAnimations"in e.document&&e.document.getAnimations().forEach(n=>{n.cancel(),this.allAnimations.add(n)}),t.register("activate",Hr.moduleName,(n,r)=>{this.allAnimations.forEach(a=>{a.cancel(),a.play()}),r(!0)}),t.register("unfocus",Hr.moduleName,(n,r)=>{this.pauseAllMedia(e),this.allAnimations.forEach(a=>a.pause()),r(!0)});let o=e.document.querySelectorAll("audio,video");for(let n=0;n<o.length;n++){let r=o[n];r.addEventListener("play",this.onMediaPlayEvent,{passive:!0}),r.addEventListener("pause",this.onMediaPauseEvent,{passive:!0})}return t.log("Setup Mounted"),!0}unmount(e,t){return e.removeEventListener("error",this.wndOnErr),e.removeEventListener("play",this.onMediaPlayEvent),e.removeEventListener("pause",this.onMediaPauseEvent),this.allAnimations.forEach(o=>o.cancel()),this.allAnimations.clear(),t.log("Setup Unmounted"),!0}};sh.moduleName="setup";var $o=sh;var lh="readium-viewport",ch=class jt extends $o{onViewportWidthChanged(e){let t=e.target;wt(t,"--RS__viewportWidth",`${t.innerWidth}px`)}mount(e,t){if(!super.mount(e,t))return!1;let o=e.document.createElement("meta");return o.dataset.readium="true",o.setAttribute("name","viewport"),o.setAttribute("id",lh),o.setAttribute("content","width=device-width, initial-scale=1.0, maximum-scale=1.0, user-scalable=no, shrink-to-fit=no"),e.document.head.appendChild(o),e.addEventListener("orientationchange",this.onViewportWidthChanged),e.addEventListener("resize",this.onViewportWidthChanged),this.onViewportWidthChanged({target:e}),t.register("get_properties",jt.moduleName,(n,r)=>{Zi(e),r(!0)}),t.register("update_properties",jt.moduleName,(n,r)=>{n["--RS__viewportWidth"]=`${e.innerWidth}px`,Vo(e,n),r(!0)}),t.register("set_property",jt.moduleName,(n,r)=>{let a=n;wt(e,a[0],a[1]),r(!0)}),t.register("remove_property",jt.moduleName,(n,r)=>{Wt(e,n),r(!0)}),t.register("activate",jt.moduleName,(n,r)=>{this.unblock(e),r(!0)}),t.log("ReflowableSetup Mounted"),!0}unmount(e,t){return t.unregisterAll(jt.moduleName),e.document.head.querySelector(`#${lh}`)?.remove(),e.removeEventListener("orientationchange",this.onViewportWidthChanged),t.log("ReflowableSetup Unmounted"),super.unmount(e,t)}};ch.moduleName="reflowable_setup";var hh=ch;var dh="readium-fixed-style",uh=class kt extends $o{mount(e,t){if(!super.mount(e,t))return!1;e.navigator.epubReadingSystem&&(e.navigator.epubReadingSystem.layoutStyle="paginated");let o=e.document.createElement("style");return o.id=dh,o.dataset.readium="true",o.textContent=`
        html, body {
            text-size-adjust: none;
            -ms-text-size-adjust: none;
            -webkit-text-size-adjust: none;
            -moz-text-size-adjust: none;

            /* Fight Safari pinches */
            touch-action: none !important;
            min-height: 100%;

            /*cursor: var() TODO*/
        }`,e.document.head.appendChild(o),t.register("set_property",kt.moduleName,(n,r)=>{let a=n;wt(e,a[0],a[1]),r(!0)}),t.register("remove_property",kt.moduleName,(n,r)=>{Wt(e,n),r(!0)}),t.register("first_visible_locator",kt.moduleName,(n,r)=>r(!1)),t.register("unfocus",kt.moduleName,(n,r)=>{H(e),r(!0)}),t.register(["focus","go_next","go_prev","go_id","go_end","go_start","go_text","go_progression"],kt.moduleName,(n,r)=>r(!0)),t.register("activate",kt.moduleName,(n,r)=>{this.unblock(e),r(!0)}),t.log("FixedSetup Mounted"),!0}unmount(e,t){return t.unregisterAll(kt.moduleName),e.document.getElementById(dh)?.remove(),t.log("FixedSetup Unmounted"),super.unmount(e,t)}};uh.moduleName="fixed_setup";var mh=uh;function gh(i,e){let t=e.map(c=>c.toUpperCase()),o=[],n=i.commonAncestorContainer,r=n.nodeType===Node.TEXT_NODE?n.parentNode:n,a=i.startContainer.ownerDocument.createTreeWalker(r,NodeFilter.SHOW_TEXT),s=a.nextNode();for(;s;){if(i.intersectsNode(s)){let c=s.parentNode,l=!1;for(;c;){if(c.nodeType===Node.ELEMENT_NODE&&t.includes(c.tagName.toUpperCase())){l=!0;break}c=c.parentNode}if(!l){let h=i.cloneRange();h.selectNode(s),h.compareBoundaryPoints(Range.START_TO_START,i)<0&&h.setStart(i.startContainer,i.startOffset),h.compareBoundaryPoints(Range.END_TO_END,i)>0&&h.setEnd(i.endContainer,i.endOffset);for(let d of h.getClientRects())o.push({left:d.left,right:d.right,top:d.top,bottom:d.bottom,width:d.width,height:d.height})}}s=a.nextNode()}return o}function to(i,e,t=!1,o=0){let n;if(Array.isArray(i))n=i;else{let l=i.getClientRects();l.length||i.commonAncestorContainer.nodeType===Node.ELEMENT_NODE&&(l=i.commonAncestorContainer.getClientRects()),n=[];for(let h of l)n.push({bottom:h.bottom,height:h.height,left:h.left,right:h.right,top:h.top,width:h.width})}if(o)for(let l of n)l.left-=o,l.top-=o,l.right+=o,l.bottom+=o,l.width+=o*2,l.height+=o*2;let r=fh(n,1,e,t),a=Dp(r,1),s=yh(a),c=4;for(let l=s.length-1;l>=0;l--){let h=s[l];if(!(h.width*h.height>c))if(s.length>1)s.splice(l,1);else break}return s}function fh(i,e,t,o=!1){for(let n=0;n<i.length;n++)for(let r=n+1;r<i.length;r++){let a=i[n],s=i[r];if(a===s)continue;let c=je(a.top,s.top,e)&&je(a.bottom,s.bottom,e),l=je(a.left,s.left,e)&&je(a.right,s.right,e);if((l&&!t&&!o||c&&!l)&&Sh(a,s,e)){let h=i.filter(u=>u!==a&&u!==s),d=Up(a,s);return h.push(d),fh(h,e,t,o)}}return i}function Up(i,e){let t=Math.min(i.left,e.left),o=Math.max(i.right,e.right),n=Math.min(i.top,e.top),r=Math.max(i.bottom,e.bottom);return{bottom:r,height:r-n,left:t,right:o,top:n,width:o-t}}function Dp(i,e){let t=new Set(i);for(let o of i){if(!(o.width>1&&o.height>1)){t.delete(o);continue}for(let n of i)if(o!==n&&t.has(n)&&Hp(n,o,e)){t.delete(o);break}}return Array.from(t)}function Hp(i,e,t){return lt(i,e.left,e.top,t)&&lt(i,e.right,e.top,t)&&lt(i,e.left,e.bottom,t)&&lt(i,e.right,e.bottom,t)}function lt(i,e,t,o){return(i.left<e||je(i.left,e,o))&&(i.right>e||je(i.right,e,o))&&(i.top<t||je(i.top,t,o))&&(i.bottom>t||je(i.bottom,t,o))}function yh(i){for(let e=0;e<i.length;e++)for(let t=e+1;t<i.length;t++){let o=i[e],n=i[t];if(o!==n&&Sh(o,n,-1)){let r=[],a,s=ph(o,n);if(s.length===1)r=s,a=o;else{let l=ph(n,o);s.length<l.length?(r=s,a=o):(r=l,a=n)}let c=i.filter(l=>l!==a);return Array.prototype.push.apply(c,r),yh(c)}}return i}function ph(i,e){let t=Wp(e,i);if(t.height===0||t.width===0)return[i];let o=[];{let n={bottom:i.bottom,height:0,left:i.left,right:t.left,top:i.top,width:0};n.width=n.right-n.left,n.height=n.bottom-n.top,n.height!==0&&n.width!==0&&o.push(n)}{let n={bottom:t.top,height:0,left:t.left,right:t.right,top:i.top,width:0};n.width=n.right-n.left,n.height=n.bottom-n.top,n.height!==0&&n.width!==0&&o.push(n)}{let n={bottom:i.bottom,height:0,left:t.left,right:t.right,top:t.bottom,width:0};n.width=n.right-n.left,n.height=n.bottom-n.top,n.height!==0&&n.width!==0&&o.push(n)}{let n={bottom:i.bottom,height:0,left:t.right,right:i.right,top:i.top,width:0};n.width=n.right-n.left,n.height=n.bottom-n.top,n.height!==0&&n.width!==0&&o.push(n)}return o}function Wp(i,e){let t=Math.max(i.left,e.left),o=Math.min(i.right,e.right),n=Math.max(i.top,e.top),r=Math.min(i.bottom,e.bottom);return{bottom:r,height:Math.max(0,r-n),left:t,right:o,top:n,width:Math.max(0,o-t)}}function Sh(i,e,t){return(i.left<e.right||t>=0&&je(i.left,e.right,t))&&(e.left<i.right||t>=0&&je(e.left,i.right,t))&&(i.top<e.bottom||t>=0&&je(i.top,e.bottom,t))&&(e.top<i.bottom||t>=0&&je(e.top,i.bottom,t))}function je(i,e,t){return Math.abs(i-e)<=t}var Jo=null,Wr=null,io=0,xi={r:255,g:255,b:255,a:1},wi=new Map,Bp=()=>{if(!Jo)if(typeof OffscreenCanvas<"u")Jo=new OffscreenCanvas(5,5),Wr=Jo.getContext("2d",{willReadFrequently:!0,desynchronized:!0});else{let i=document.createElement("canvas");i.width=5,i.height=5,Jo=i,Wr=i.getContext("2d",{willReadFrequently:!0,desynchronized:!0})}return Wr},jp=i=>{if(!i)return!0;let e=i.trim().toLowerCase();return e.startsWith("var(")||["transparent","currentcolor","inherit","initial","revert","unset","revert-layer"].includes(e)?!0:["linear-gradient","radial-gradient","conic-gradient","repeating-linear-gradient","repeating-radial-gradient","repeating-conic-gradient"].some(t=>e.includes(t))},Zo=(i,e)=>{console.warn(`[Decorator] Could not parse color: "${i}". ${e} Falling back to ${JSON.stringify(xi)} to compute contrast. Please use a CSS color value that can be computed to RGB(A).`)},ct=(i,e=null)=>{let t=e?`${i}|${e}`:i,o=wi.get(t);if(o!==void 0)return o??xi;if(jp(i))return Zo(i,"Unsupported color format or special value."),wi.set(t,null),xi;let n=Bp();if(!n)return Zo(i,"Could not get canvas context."),wi.set(t,null),xi;try{io===0&&n.clearRect(0,0,5,5);let r=io%5,a=Math.floor(io/5);n.clearRect(r,a,1,1),e&&(n.fillStyle=e,n.fillRect(r,a,1,1)),n.fillStyle=i,n.fillRect(r,a,1,1);let s=n.getImageData(r,a,1,1);io=(io+1)%25;let[c,l,h,d]=s.data;if(d===0)return Zo(i,"Fully transparent color."),wi.set(t,null),xi;let u={r:c,g:l,b:h,a:d/255};return wi.set(t,u),u}catch(r){return Zo(i,`Error: ${r instanceof Error?r.message:String(r)}`),wi.set(t,null),xi}},Br=i=>{let e=i/255;return e<=.03928?e/12.92:Math.pow((e+.055)/1.055,2.4)},Qo=i=>{let e=Br(i.r),t=Br(i.g),o=Br(i.b);return .2126*e+.7152*t+.0722*o},oo=(i,e)=>{let t=typeof i=="string"?ct(i):i,o=typeof e=="string"?ct(e):e,n=Qo(t),r=Qo(o),a=Math.max(n,r),s=Math.min(n,r);return(a+.05)/(s+.05)},en=(i,e=null)=>{let t=ct(i,e),o=oo(t,{r:255,g:255,b:255,a:1}),n=oo(t,{r:0,g:0,b:0,a:1});return o>n};var tn=(i,e=null)=>en(i,e)?"white":"black",Gp=i=>{let e=i.a!==void 0?i.a:1;return`rgba(${Math.round(i.r)}, ${Math.round(i.g)}, ${Math.round(i.b)}, ${e})`},Vp=(i,e)=>({r:Math.min(255,i.r+(255-i.r)*e),g:Math.min(255,i.g+(255-i.g)*e),b:Math.min(255,i.b+(255-i.b)*e),a:i.a??1}),Kp=(i,e)=>({r:Math.max(0,i.r*(1-e)),g:Math.max(0,i.g*(1-e)),b:Math.max(0,i.b*(1-e)),a:i.a??1}),Ct=(i,e=null,t=3)=>{let o=ct(i),n=e?ct(e):{r:255,g:255,b:255,a:1},r=oo(o,n);if(r>=t)return i;let a=Qo(n)<.5,s={...o,a:o.a??1},c=20,l=.1;for(let h=0;h<c&&(a?s=Vp(s,l):s=Kp(s,l),r=oo(s,n),!(r>=t));h++);return Gp(s)};var bh=()=>typeof navigator>"u"?"":navigator.userAgent||"",_h=()=>typeof navigator>"u"?void 0:navigator.userAgentData||void 0,on=class{constructor(){let e=_h(),t=bh(),o=r=>(typeof r=="string"||typeof r=="number")&&r?String(r).replace(/_/g,".").split(".").map(a=>parseInt(a)||0):[],n=(r="")=>{if(!r)return[];let a=new RegExp("^.*"+r+"[ :\\/]?(\\d+([\\._]\\d+)*).*$");return a.test(t)?o(t.replace(a,"$1")):[]};this.OS=(r=>(/(macOS|Mac OS X)/.test(t)?(/\(iP(hone|od touch);/.test(t)&&(r.iOS=n("CPU (?:iPhone )?OS ")),/\(iPad;/.test(t)?r.iOS=r.iPadOS=n("CPU (?:iPhone )?OS "):/(macOS|Mac OS X) \d/.test(t)&&(document.ontouchend!==void 0?r.iOS=r.iPadOS=n():r.macOS=n("(?:macOS|Mac OS X) "))):/Windows( NT)? \d/.test(t)?r.Windows=(a=>a[0]!==6||!a[1]?a:a[1]===1?[7]:a[1]===2?[8]:[8,1])(n("Windows(?: NT)?")):/Android \d/.test(t)?r.Android=n("Android"):/CrOS/.test(t)?r.ChromeOS=n():/X11;/.test(t)&&(r.Linux=n()),r))({}),e&&e.getHighEntropyValues(["architecture","model","platform","platformVersion","uaFullVersion"]).then(r=>(a=>{let s=r.platform,c=r.platformVersion;if(!(!s||!c)){if(/^i(OS|P(hone|od touch))$/.test(s))a.iOS=o(c);else if(/^iPad(OS)?$/.test(s))a.iOS=a.iPadOS=o(c);else if(/^(macOS|(Mac )?OS X|Mac(Intel)?)$/.test(s))document.ontouchend!==void 0?a.iOS=a.iPadOS=o():a.macOS=o(c);else if(/^(Microsoft )?Windows$/.test(s))a.Windows=o(c);else if(/^(Google )?Android$/.test(s))a.Android=o(c);else if(/^((Google )?Chrome OS|CrOS)$/.test(s))a.ChromeOS=o(c);else if(/^(Linux|Ubuntu|X11)$/.test(s))a.Linux=o(c);else return;Object.keys(this.OS).forEach(l=>delete this.OS[l]),Object.assign(this.OS,a)}})({})),this.UA=(r=>{let a=!1;if(e&&Array.isArray(e.brands)){let s=e.brands.reduce((c,l)=>(c[l.brand]=[l.version*1],c),{});s["Google Chrome"]?(a=!0,r.Blink=r.Chromium=s.Chromium||[],r.Chrome=s["Google Chrome"]):s["Microsoft Edge"]?(a=!0,r.Blink=r.Chromium=s.Chromium||[],r.Edge=s["Microsoft Edge"]):s.Opera&&(a=!0,r.Blink=r.Chromium=s.Chromium||[],r.Opera=s.Opera)}return a||(/ Gecko\/\d/.test(t)?(r.Gecko=n("rv"),/ Waterfox\/\d/.test(t)?r.Waterfox=n("Waterfox"):/ Firefox\/\d/.test(t)&&(r.Firefox=n("Firefox"))):/ Edge\/\d/.test(t)?(r.EdgeHTML=n("Edge"),r.Edge=r.EdgeHTML):/ Chrom(ium|e)\/\d/.test(t)?(r.Blink=r.Chromium=(s=>s[0]?s:n("Chrome"))(n("Chromium")),/ EdgA?\/\d/.test(t)?r.Edge=(s=>s[0]?s:n("Edg"))(n("EdgA")):/ OPR\/\d/.test(t)?r.Opera=n("OPR"):/ Vivaldi\/\d/.test(t)?r.Vivaldi=n("Vivaldi"):/ Silk\/\d/.test(t)?r.Silk=n("Silk"):/ UCBrowser\/\d/.test(t)?r.UCBrowser=n("UCBrowser"):/ Phoebe\/\d/.test(t)?r.Phoebe=n("Phoebe"):r.Chrome=(s=>s[0]?s:r.Chromium)(n("Chrome"))):/ AppleWebKit\/\d/.test(t)?(r.WebKit=n("AppleWebKit"),/ CriOS \d/.test(t)?r.Chrome=n("CriOS"):/ FxiOS \d/.test(t)?r.Firefox=n("FxiOS"):/ EdgiOS\/\d/.test(t)?r.Edge=n("EdgiOS"):/ Version\/\d/.test(t)&&(r.Safari=n("Version"))):/ Trident\/\d/.test(t)&&(r.Trident=n("Trident"),r.InternetExplorer=(s=>s[0]?s:n("MSIE"))(n("rv")))),/[\[; ]FB(AN|_IAB)\//.test(t)&&(r.Facebook=n("FBAV")),/ Line\/\d/.test(t)&&(r.LINE=n("Line")),r})({}),this.Env={get:()=>[this.OS,this.UA].reduce((r,a)=>{for(let s in a)a[s]&&r.push(s);return r},[])}}},jr=class extends on{get iOSRequest(){let e=_h(),t=bh();if(this.OS.iOS&&!this.OS.iPadOS)return"mobile";if(this.OS.iPadOS)return/\(iPad;/.test(t)||e&&/^iPad(OS)?$/.test(e.platform)?"mobile":"desktop"}},Gr=new on,Yp=new jr;var vh=["div","span","p","br","hr","b","i","em","strong","s","u","mark","small","sub","sup","abbr","cite","code","data","dfn","kbd","q","samp","time","var","blockquote","pre","svg","g","path","circle","ellipse","rect","line","polygon","polyline","text","tspan","defs","use"],Xp=/^on/i,qp=new Set(["href","src","action","formaction","xlink:href"]),$p=/^\s*(javascript|data):/i;function wh(i,e){let t=i.document.createElement("div");if("Sanitizer"in i&&typeof t.setHTML=="function")try{let n=new i.Sanitizer({allowElements:vh});return t.setHTML(e,{sanitizer:n}),t.firstElementChild}catch{}let o=i.document.implementation.createHTMLDocument("");for(o.body.innerHTML=e,Jp(o.body,new Set(vh));o.body.firstChild;)t.appendChild(i.document.adoptNode(o.body.firstChild));return t.firstElementChild}function Jp(i,e){let t=Array.from(i.querySelectorAll("*")).reverse();for(let o of t){if(!e.has(o.localName)){o.replaceWith(...Array.from(o.childNodes));continue}for(let{name:n,value:r}of Array.from(o.attributes))(Xp.test(n)||qp.has(n)&&$p.test(r))&&o.removeAttribute(n)}}function Vr(i){switch(i){case L.Mask:return"rgba(255, 255, 255, 0.5)";case L.Highlight:case L.HighlightUnderline:return"#FFFF00";default:return"#FF0000"}}var L={Highlight:"highlight",HighlightUnderline:"highlightUnderline",Underline:"underline",Strikethrough:"strikethrough",Outline:"outline",TextColor:"textColor",Mask:"mask",Template:"template"},kh=(i=>(i.Wrap="wrap",i.Viewport="viewport",i.Bounds="bounds",i.Page="page",i))(kh||{}),Ch=(i=>(i.Boxes="boxes",i.Bounds="bounds",i))(Ch||{}),Zp=()=>"Highlight"in window,xh=["IMG","IMAGE","AUDIO","VIDEO","SVG"],Kr=class{constructor(e,t,o,n){this.wnd=e,this.comms=t,this.id=o,this.name=n,this.items=[],this.lastItemId=0,this.container=void 0,this._activatable=!1,this._hoverable=!1,this.hoveredItem=void 0,this.experimentalHighlights=!1,this._tintSubKeys=new Map,this._subKeyCounter=0,this.maskSvg=void 0,this.shadowHost=void 0,this.shadowRoot=void 0,this.currentRender=0,Zp()&&(this.experimentalHighlights=!0,this.notTextFlag=new Map),this.activationHandler=this.handleActivation.bind(this),this.wnd.document.addEventListener("pointerup",this.activationHandler),this.hoverHandler=this.handleHover.bind(this),this.wnd.document.addEventListener("pointermove",this.hoverHandler)}get activatable(){return this._activatable}set activatable(e){this._activatable=e}get hoverable(){return this._hoverable}set hoverable(e){if(this._hoverable=e,!e&&this.hoveredItem){let t=this.hoveredItem.range.getBoundingClientRect(),o=this.wnd.devicePixelRatio;this.comms.send("decoration_pointer_leave",{decorationId:this.hoveredItem.decoration.id,group:this.name,rect:{top:t.top*o,left:t.left*o,width:t.width*o,height:t.height*o}}),this.hoveredItem=void 0}}add(e){let t=`${this.id}-${this.lastItemId++}`,o=it(this.wnd.document,e.locator);if(!o){this.comms.log("Can't locate DOM range for decoration",e);return}let n=o.commonAncestorContainer;if(n.nodeType!==Node.TEXT_NODE&&this.experimentalHighlights&&(xh.includes(n.nodeName.toUpperCase())&&this.notTextFlag?.set(t,!0),o.cloneContents().querySelector(xh.join(", ").toLowerCase())&&this.notTextFlag?.set(t,!0),(n.textContent?.trim()||"").length===0&&this.notTextFlag?.set(t,!0)),this.experimentalHighlights&&!this.notTextFlag?.has(t)){let a=s=>{for(;s&&s.nodeType===Node.ELEMENT_NODE;){if(s.namespaceURI?.includes("svg"))return!0;s=s.parentNode}return!1};(a(o.startContainer)||a(o.endContainer))&&this.notTextFlag?.set(t,!0)}if(this.experimentalHighlights){let{type:a}=e.style,{layout:s,width:c,expand:l}=e.style;a!==L.TextColor&&(a===L.Outline||a===L.Template||a===L.Mask||s!==void 0&&s!=="boxes"||c!==void 0&&c!=="wrap"||l)&&this.notTextFlag?.set(t,!0)}let r={decoration:e,id:t,range:o,hitRects:[],clickableElements:void 0,container:void 0};this.items.push(r),this.layout(r),r.hitRects=this.clientRectsToDocCoords(to(r.range,!1,!1,(r.decoration.style.expand??0)+this.hitGap())),this.renderLayout([r])}remove(e){let t=this.items.findIndex(r=>r.decoration.id===e);if(t<0)return;let o=this.items[t],n=o.decoration.style?.type===L.Mask;if(this.items.splice(t,1),o.clickableElements=void 0,o.container&&(o.container.remove(),o.container=void 0),this.experimentalHighlights&&!this.notTextFlag?.has(o.id)&&o.highlightSubKey){let r=this.wnd.CSS.highlights;r.get(o.highlightSubKey)?.delete(o.range),this.items.some(s=>s.highlightSubKey===o.highlightSubKey)||r.delete(o.highlightSubKey);let a=this.wnd.document.getElementById(`${this.id}-style`);a&&this._rebuildHighlightStylesheet(a)}this.notTextFlag?.delete(o.id),this.hoveredItem===o&&(this.hoveredItem=void 0),n&&this.updateSharedMask()}update(e){this.remove(e.id),this.add(e)}clear(){this.clearContainer(),this.items.length=0,this.notTextFlag?.clear(),this.hoveredItem=void 0,this.maskSvg&&(this.maskSvg.remove(),this.maskSvg=void 0),this.shadowHost&&(this.shadowHost.remove(),this.shadowHost=void 0,this.shadowRoot=void 0)}destroy(){this.clear(),this.wnd.document.removeEventListener("pointerup",this.activationHandler),this.wnd.document.removeEventListener("pointermove",this.hoverHandler)}clientRectsToDocCoords(e){let t=yi(this.wnd),o=t.xDocOffset,n=t.yDocOffset;return o===0&&n===0?e:e.map(r=>({left:r.left+o,top:r.top+n,right:r.right+o,bottom:r.bottom+n,width:r.width,height:r.height}))}pointerToDocCoords(e){let t=yi(this.wnd);return{docX:e.clientX+t.xDocOffset,docY:e.clientY+t.yDocOffset}}effectiveZoom(){if(!Gr.UA.Blink)return 1;let e=parseFloat(this.wnd.getComputedStyle(this.wnd.document.documentElement).zoom),t=parseFloat(this.wnd.getComputedStyle(this.wnd.document.body).zoom);return(e||1)*(t||1)}hitGap(){return 2*this.effectiveZoom()}handleActivation(e){if(!this._activatable)return;let{docX:t,docY:o}=this.pointerToDocCoords(e),n=this.wnd.devicePixelRatio;for(let r of this.items){let a;if(r.decoration.style.type===L.Template)for(let s of r.clickableElements??[]){let c=s.getBoundingClientRect();if(lt(c,e.clientX,e.clientY,0)){a=c;break}}else for(let s of r.hitRects)if(lt(s,t,o,0)){a=r.range.getBoundingClientRect();break}if(a){this.comms.send("decoration_activated",{decorationId:r.decoration.id,group:this.name,rect:{top:a.top*n,left:a.left*n,width:a.width*n,height:a.height*n},point:{x:e.clientX*n,y:e.clientY*n}});return}}}handleHover(e){if(!this._hoverable)return;let{docX:t,docY:o}=this.pointerToDocCoords(e),n=this.wnd.devicePixelRatio,r,a;for(let s of this.items){if(s.decoration.style.type===L.Template)for(let c of s.clickableElements??[]){let l=c.getBoundingClientRect();if(lt(l,e.clientX,e.clientY,0)){r=s,a=l;break}}else for(let c of s.hitRects)if(lt(c,t,o,0)){r=s,a=s.range.getBoundingClientRect();break}if(r)break}if(r!==this.hoveredItem){if(this.hoveredItem){let s=this.hoveredItem.range.commonAncestorContainer.isConnected?this.hoveredItem.range.getBoundingClientRect():null;this.comms.send("decoration_pointer_leave",{decorationId:this.hoveredItem.decoration.id,group:this.name,rect:s?{top:s.top*n,left:s.left*n,width:s.width*n,height:s.height*n}:void 0,point:{x:e.clientX*n,y:e.clientY*n}})}this.hoveredItem=r,r&&a&&this.comms.send("decoration_pointer_enter",{decorationId:r.decoration.id,group:this.name,rect:{top:a.top*n,left:a.left*n,width:a.width*n,height:a.height*n},point:{x:e.clientX*n,y:e.clientY*n}})}}requestLayout(){this.wnd.cancelAnimationFrame(this.currentRender),this.clearContainer(),this.wnd.document.fonts.ready.then(()=>{this.currentRender=this.wnd.requestAnimationFrame(()=>{this.items.forEach(e=>{this.layout(e),e.hitRects=this.clientRectsToDocCoords(to(e.range,!1,!1,(e.decoration.style.expand??0)+this.hitGap()))}),this.renderLayout(this.items),this.updateSharedMask()})})}experimentalLayout(e){let t=this.requireContainer(!0),o=this.wnd.CSS.highlights,n=e.decoration.style,r=n.type??L.Highlight,a=n.tint??Vr(r),s=n.width,c=n.layout,l=this._getSubKey(r,a);e.highlightSubKey&&(o.get(e.highlightSubKey)?.delete(e.range),e.highlightSubKey!==l&&!this.items.some(g=>g!==e&&g.highlightSubKey===e.highlightSubKey)&&o.delete(e.highlightSubKey)),e.highlightSubKey=l;let h;o.has(l)?h=o.get(l):(h=new this.wnd.Highlight,o.set(l,h));let d=(g,f)=>this.wnd.document.caretPositionFromPoint?.(g,f)??null;if(r===L.TextColor&&(c==="bounds"||s==="bounds"||s==="page")){let g=yi(this.wnd);if(g.isVertical)console.warn("Vertical writing detected: caretPositionFromPoint has known bugs, falling back to original range"),h.add(e.range);else{let f=e.range.getBoundingClientRect(),y,w;s==="page"?(y=Math.floor(g.inlineStart(f)/g.pageInlineSize)*g.pageInlineSize,w=g.pageInlineSize):(y=g.inlineStart(f),w=g.inlineSize(f));let x=d(y,g.blockStart(f)+1),C=d(y+w,g.blockStart(f)+g.blockSize(f)-1);if(x&&C){let T=this.wnd.document.createRange();T.setStart(x.offsetNode,x.offset),T.setEnd(C.offsetNode,C.offset),h.add(T),e.range=T}else h.add(e.range)}}else h.add(e.range);let u=this.getBackgroundColor(),m=n.enforceContrast!==!1?Ct(a,u):a,p;switch(r){case L.Underline:p=`::highlight(${l}) {
                    text-decoration: underline;
                    text-decoration-color: ${m};
                    text-decoration-thickness: 0.1em;
                }`;break;case L.Strikethrough:p=`::highlight(${l}) {
                    text-decoration: line-through;
                    text-decoration-color: ${m};
                    text-decoration-thickness: 0.1em;
                }`;break;case L.Outline:p=`::highlight(${l}) {
                    outline: 2px solid ${m};
                    outline-offset: 1px;
                }`;break;case L.TextColor:p=`::highlight(${l}) {
                    color: ${m};
                }`;break;case L.HighlightUnderline:{let{r:g,g:f,b:y}=ct(m),w=`rgba(${g}, ${f}, ${y}, 0.3)`;p=`::highlight(${l}) {
                    color: ${tn(m,u)};
                    background-color: ${w};
                    text-decoration: underline;
                    text-decoration-color: ${m};
                    text-decoration-thickness: 0.1em;
                }`;break}case L.Highlight:default:p=`::highlight(${l}) {
                    color: ${tn(m,u)};
                    background-color: ${m};
                }`}e.highlightCSS=p,this._rebuildHighlightStylesheet(t)}_getSubKey(e,t){let o=`${e}::${t}`,n=this._tintSubKeys.get(o);return n||(n=`${this.id}--${this._subKeyCounter++}`,this._tintSubKeys.set(o,n)),n}_rebuildHighlightStylesheet(e){let t=new Set,o=[];for(let n of this.items)n.highlightSubKey&&n.highlightCSS&&!t.has(n.highlightSubKey)&&(t.add(n.highlightSubKey),o.push(n.highlightCSS));e.innerHTML=o.join(`
`)}layout(e){if(this.experimentalHighlights&&!this.notTextFlag?.has(e.id))return this.experimentalLayout(e);let t=this.wnd.document.createElement("div");t.setAttribute("id",e.id),t.dataset.highlightId=e.decoration.id,t.style.setProperty("pointer-events","none");let o=yi(this.wnd),n=1/this.effectiveZoom(),r=e.decoration.style.expand??0,a=(d,u,m,p=0)=>{let g=e.decoration?.style?.width,f=u;switch(g){case"viewport":{let y=Math.floor(o.inlineStart(f)/o.viewportInlineSize)*o.viewportInlineSize;o.applyPosition(d,y+o.inlineScrollOffset+p,o.blockStart(f)+o.blockScrollOffset,o.viewportInlineSize-2*p,o.blockSize(f),n);break}case"page":{let y=Math.floor(o.inlineStart(f)/o.pageInlineSize)*o.pageInlineSize;o.applyPosition(d,y+o.inlineScrollOffset+p,o.blockStart(f)+o.blockScrollOffset,o.pageInlineSize-2*p,o.blockSize(f),n);break}case"bounds":{o.applyPosition(d,o.inlineStart(m)+o.inlineScrollOffset,o.blockStart(f)+o.blockScrollOffset,o.inlineSize(m),o.blockSize(f),n);break}default:o.applyPosition(d,o.inlineStart(f)+o.inlineScrollOffset,o.blockStart(f)+o.blockScrollOffset,o.inlineSize(f),o.blockSize(f),n)}},s=e.range.getBoundingClientRect(),c=e.decoration.style,l=(()=>{if(c.type!==L.Outline)return 0;let d=c.width;return d==="page"||d==="viewport"?3:0})(),h;if(c.type===L.Template){c.stylesheet&&this.injectCustomStylesheet(c.stylesheet);let d=wh(this.wnd,c.element);if(!d){e.container=t,e.clickableElements=[];return}d.style.setProperty("pointer-events","none"),h=d}else{let d=c,u=d.type??L.Highlight,m=d.tint??Vr(u);if(u===L.TextColor){e.container=t,e.clickableElements=[];return}if(u===L.Mask){e.container=t,e.clickableElements=[],this.updateSharedMask();return}let p=this.getCurrentDarkMode(),g=this.getBackgroundColor(),f=d.enforceContrast!==!1,y=(()=>{switch(u){case L.Underline:{let x=f?Ct(m,g):m,C=d.layout==="bounds",[T,Y]=o.isVertical?["border-right","border-left"]:["border-bottom","border-top"];return[C?`${Y}: 0.1em solid ${x} !important`:null,`${T}: 0.1em solid ${x} !important`,"background-color: transparent !important","box-sizing: border-box !important"].filter(Boolean).join("; ")}case L.Strikethrough:{let x=f?Ct(m,g):m;return d.layout==="bounds"?[`background: repeating-linear-gradient(-45deg, transparent, transparent 19px, ${x} 19px, ${x} 20px) !important`,"background-color: transparent !important","box-sizing: border-box !important"].join("; "):[`background-color: ${x} !important`,"box-sizing: border-box !important"].join("; ")}case L.Outline:return[`outline: 2px solid ${f?Ct(m,g):m} !important`,"outline-offset: 1px !important","background-color: transparent !important","box-sizing: border-box !important"].join("; ");case L.HighlightUnderline:{let x=f?Ct(m,g):m,{r:C,g:T,b:Y}=ct(x),W=`rgba(${C}, ${T}, ${Y}, 0.3)`,V=d.layout==="bounds",[ci,k]=o.isVertical?["border-right","border-left"]:["border-bottom","border-top"];return[`background-color: ${W} !important`,V?`${k}: 0.1em solid ${x} !important`:null,`${ci}: 0.1em solid ${x} !important`,"box-sizing: border-box !important"].filter(Boolean).join("; ")}case L.Highlight:default:return[`background-color: ${f?Ct(m,g):m} !important`,`mix-blend-mode: ${p?"exclusion":"multiply"} !important`,"opacity: 1 !important","box-sizing: border-box !important"].join("; ")}})(),w=this.wnd.document.createElement("template");w.innerHTML=`<div data-readium="true" class="readium-${u}" style="${y}"></div>`.trim(),h=w.content.firstElementChild}if(e.decoration?.style?.layout==="bounds"){let d=h.cloneNode(!0);d.style.setProperty("pointer-events","none");let u=r?{left:s.left-r,right:s.right+r,top:s.top-r,bottom:s.bottom+r,width:s.width+r*2,height:s.height+r*2}:s;a(d,u,s,l),t.append(d)}else{let d=c.type,u=d===L.Underline||d===L.Strikethrough,m=d===L.Strikethrough,p=u?gh(e.range,["rt","rp"]):e.range,g=to(p,!0,o.isVertical,u?0:r);g=g.sort((f,y)=>o.isVertical?(o.isVertLR?1:-1)*(f.left-y.left):f.top-y.top);for(let f of g){let y=h.cloneNode(!0);y.style.setProperty("pointer-events","none");let w=f;if(m){let x=o.blockSize(f)*.1,C=o.blockStart(f)+o.blockSize(f)/2-x/2;w=o.isVertical?{left:C,right:C+x,top:f.top,bottom:f.bottom,width:x,height:f.height}:{top:C,bottom:C+x,left:f.left,right:f.right,height:x,width:f.width}}r&&u&&(w=o.isVertical?{...w,top:w.top-r,bottom:w.bottom+r,height:w.height+r*2}:{...w,left:w.left-r,right:w.right+r,width:w.width+r*2}),a(y,w,s,l),t.append(y)}}e.container=t,e.clickableElements=Array.from(t.querySelectorAll("[data-activable='1']")),e.clickableElements.length||(e.clickableElements=Array.from(t.children))}renderLayout(e){this.wnd.cancelAnimationFrame(this.currentRender),this.currentRender=this.wnd.requestAnimationFrame(()=>{e=e.filter(t=>!this.experimentalHighlights||!!this.notTextFlag?.has(t.id)),!(!e||e.length===0)&&this.requireContainer().append(...e.map(t=>t.container).filter(t=>!!t))})}requireContainer(e=!1){if(e){let t;return this.wnd.document.getElementById(`${this.id}-style`)?t=this.wnd.document.getElementById(`${this.id}-style`):(t=this.wnd.document.createElement("style"),t.dataset.readium="true",t.id=`${this.id}-style`,this.wnd.document.head.appendChild(t)),t}return this.container||(this.shadowRoot||(this.shadowHost=this.wnd.document.createElement("div"),this.shadowHost.style.cssText="position:absolute;top:0;left:0;width:100%;height:100%;pointer-events:none",this.wnd.document.body.appendChild(this.shadowHost),this.shadowRoot=this.shadowHost.attachShadow({mode:"open"})),this.container=this.wnd.document.createElement("div"),this.container.setAttribute("id",this.id),this.container.dataset.group=this.name,this.container.dataset.readium="true",this.container.style.setProperty("pointer-events","none"),this.container.style.display="contents",this.shadowRoot.appendChild(this.container)),this.container}getCurrentDarkMode(){return Mr(this.wnd,"--USER__appearance")==="readium-night-on"||en(this.getBackgroundColor())}getBackgroundColor(){return Mr(this.wnd,"--USER__backgroundColor")||this.wnd.getComputedStyle(this.wnd.document.documentElement).getPropertyValue("background-color")}updateSharedMask(){let e=this.items.filter(u=>u.decoration.style?.type===L.Mask);if(e.length===0){this.maskSvg&&(this.maskSvg.remove(),this.maskSvg=void 0),this.shadowRoot&&(this.shadowRoot.innerHTML="");return}let t=yi(this.wnd),o=1/this.effectiveZoom(),n=this.wnd.document.documentElement,r=n.scrollWidth,a=n.scrollHeight,s=[];for(let u of e){let m=u.decoration.style,p=m.layout??"boxes",g=m.width??"wrap",f=m.expand??0,y=u.range.getBoundingClientRect(),w=p==="bounds"?[f?{left:y.left-f,top:y.top-f,right:y.right+f,bottom:y.bottom+f,width:y.width+f*2,height:y.height+f*2}:y]:to(u.range,!1,!1,f);for(let x of w){let C;switch(g){case"viewport":{let T=Math.floor(t.inlineStart(x)/t.viewportInlineSize)*t.viewportInlineSize;C=t.toRect(T,t.blockStart(x),t.viewportInlineSize,t.blockSize(x));break}case"page":{let T=Math.floor(t.inlineStart(x)/t.pageInlineSize)*t.pageInlineSize;C=t.toRect(T,t.blockStart(x),t.pageInlineSize,t.blockSize(x));break}case"bounds":{C=t.toRect(t.inlineStart(y),t.blockStart(x),t.inlineSize(y),t.blockSize(x));break}default:C=t.toRect(t.inlineStart(x),t.blockStart(x),t.inlineSize(x),t.blockSize(x))}s.push(C)}}let c=[`M0 0 H${r} V${a} H0 Z`,...s.map(u=>{let m=(u.left+t.xDocOffset)*o,p=(u.top+t.yDocOffset)*o,g=(u.right+t.xDocOffset)*o,f=(u.bottom+t.yDocOffset)*o;return`M${m} ${p} H${g} V${f} H${m} Z`})].join(" "),l="http://www.w3.org/2000/svg";if(!this.maskSvg){this.shadowRoot||(this.shadowHost=this.wnd.document.createElement("div"),this.shadowHost.style.cssText="position:absolute;top:0;left:0;width:100%;height:100%;pointer-events:none",this.wnd.document.body.appendChild(this.shadowHost),this.shadowRoot=this.shadowHost.attachShadow({mode:"open"})),this.maskSvg=this.wnd.document.createElementNS(l,"svg"),this.maskSvg.style.cssText=`position:absolute;top:0;left:0;width:${r}px;height:${a}px;pointer-events:none;z-index:9999`,this.maskSvg.dataset.readium="true";let u=this.wnd.document.createElementNS(l,"defs"),m=this.wnd.document.createElementNS(l,"clipPath"),p=`${this.id}-mask-clip`;m.setAttribute("id",p),m.setAttribute("clipPathUnits","userSpaceOnUse");let g=this.wnd.document.createElementNS(l,"path");g.setAttribute("clip-rule","evenodd"),m.appendChild(g),u.appendChild(m),this.maskSvg.appendChild(u);let f=this.wnd.document.createElementNS(l,"rect");f.setAttribute("id",`${this.id}-mask-rect`),f.setAttribute("clip-path",`url(#${p})`),f.style.pointerEvents="none",this.maskSvg.appendChild(f),this.shadowRoot.appendChild(this.maskSvg)}this.maskSvg.style.width=`${r}px`,this.maskSvg.style.height=`${a}px`;let h=this.maskSvg.querySelector("path");h&&h.setAttribute("d",c);let d=this.maskSvg.querySelector("rect");if(d){let u=e[0].decoration.style.tint,m=u??this.getBackgroundColor()??Vr(L.Mask),p=u?"1":"0.5";d.setAttribute("x","0"),d.setAttribute("y","0"),d.setAttribute("width",String(r)),d.setAttribute("height",String(a)),d.setAttribute("fill",m),d.setAttribute("fill-opacity",p)}}injectCustomStylesheet(e){let t=`${this.id}-custom-style`,o=this.wnd.document.getElementById(t);o||(o=this.wnd.document.createElement("style"),o.id=t,o.dataset.readium="true",this.wnd.document.head.appendChild(o)),o.innerHTML=e}clearContainer(){if(this.experimentalHighlights){let e=this.wnd.CSS.highlights;for(let t of this._tintSubKeys.values())e.delete(t);this._tintSubKeys.clear(),this._subKeyCounter=0}this.wnd.document.getElementById(`${this.id}-custom-style`)?.remove(),this.container&&(this.container.remove(),this.container=void 0)}},Rh=class no extends Te{constructor(){super(...arguments),this.resizeFrame=0,this.lastGroupId=0,this.groups=new Map,this.handleResizer=this.handleResize.bind(this)}cleanup(){this.groups.forEach(e=>e.destroy()),this.groups.clear()}updateHighlightStyles(){this.groups.forEach(e=>{e.requestLayout()})}handleResize(){this.wnd.clearTimeout(this.resizeFrame),this.resizeFrame=this.wnd.setTimeout(()=>{this.groups.forEach(e=>{e.experimentalHighlights||e.requestLayout()})},50)}mount(e,t){return this.wnd=e,t.register("decorate",no.moduleName,(o,n)=>{let r=o;(r.action==="add"||r.action==="update")&&r.decoration.locator&&(r.decoration.locator=B.deserialize(r.decoration.locator)),this.groups.has(r.group)||this.groups.set(r.group,new Kr(e,t,`readium-decoration-${this.lastGroupId++}`,r.group));let a=this.groups.get(r.group);switch(r.action){case"add":a?.add(r.decoration);break;case"remove":a?.remove(r.decoration.id);break;case"clear":a?.clear();break;case"update":a?.update(r.decoration);break}n(!0)}),t.register("decoration_activatable",no.moduleName,(o,n)=>{let r=o,a=this.groups.get(r.group);a&&(a.activatable=r.activatable),n(!0)}),t.register("decoration_hoverable",no.moduleName,(o,n)=>{let r=o,a=this.groups.get(r.group);a&&(a.hoverable=r.hoverable),n(!0)}),this.resizeObserver=new ResizeObserver(()=>e.requestAnimationFrame(()=>this.handleResize())),this.resizeObserver.observe(e.document.documentElement),e.addEventListener("orientationchange",this.handleResizer),e.addEventListener("resize",this.handleResizer),this.styleObserver=new MutationObserver(o=>{o.some(n=>n.type==="attributes"&&n.attributeName==="style"&&n.oldValue!==n.target.getAttribute("style"))&&this.updateHighlightStyles()}),this.styleObserver.observe(e.document.documentElement,{attributes:!0,attributeFilter:["style"],attributeOldValue:!0}),t.log("Decorator Mounted"),!0}unmount(e,t){return e.removeEventListener("orientationchange",this.handleResizer),e.removeEventListener("resize",this.handleResizer),t.unregisterAll(no.moduleName),this.resizeObserver.disconnect(),this.styleObserver.disconnect(),this.cleanup(),t.log("Decorator Unmounted"),!0}};Rh.moduleName="decorator";var Yr=Rh;var Ph=class Gt extends Te{wndOnErr(e){this.comms?.send("error",{message:e.message,filename:e.filename,lineno:e.lineno,colno:e.colno})}mount(e,t){return this.comms=t,e.addEventListener("error",this.wndOnErr,!1),t.register("get_properties",Gt.moduleName,(o,n)=>{Zi(e),n(!0)}),t.register("update_properties",Gt.moduleName,(o,n)=>{Vo(e,o),n(!0)}),t.register("set_property",Gt.moduleName,(o,n)=>{let r=o;wt(e,r[0],r[1]),n(!0)}),t.register("remove_property",Gt.moduleName,(o,n)=>{Wt(e,o),n(!0)}),t.register("activate",Gt.moduleName,(o,n)=>{n(!0)}),t.log("WebPubSetup Mounted"),!0}unmount(e,t){return t.unregisterAll(Gt.moduleName),e.removeEventListener("error",this.wndOnErr),t.log("WebPubSetup Unmounted"),!0}};Ph.moduleName="webpub_setup";var Eh=Ph;var Th=class Xr extends Te{constructor(){super(...arguments),this.styleElement=null,this.beforePrintHandler=null,this.configApplied=!1}setupPrintProtection(e,t){if(!t.disable)return;let o=e.document.createElement("style");o.textContent=`
            @media print {
                body * {
                    display: none !important;
                }
                body::after {
                    content: "${t.watermark||"Printing has been disabled"}";
                    font-size: 200%;
                    display: block;
                    text-align: center;
                    margin-top: 50vh;
                    transform: translateY(-50%);
                }
            }
        `,e.document.head.appendChild(o),this.styleElement=o,this.beforePrintHandler=n=>(n.preventDefault(),!1),e.addEventListener("beforeprint",this.beforePrintHandler)}registerPrintHandlers(){this.comms?.register("print_protection",Xr.moduleName,e=>{let t=e;return this.configApplied||(this.configApplied=!0,this.setupPrintProtection(this.wnd,t),this.comms?.log("Print protection configuration applied")),!0})}mount(e,t){return this.wnd=e,this.comms=t,this.registerPrintHandlers(),!0}unmount(e,t){return this.beforePrintHandler&&(e.removeEventListener("beforeprint",this.beforePrintHandler),this.beforePrintHandler=null),this.styleElement?.parentNode&&(this.styleElement.parentNode.removeChild(this.styleElement),this.styleElement=null),this.comms?.unregisterAll(Xr.moduleName),this.configApplied=!1,!0}};Th.moduleName="print_protection";var Fh=Th;var zh="readium-cjk-vertical-snapper-style",Lh=class Le extends ue{constructor(){super(...arguments),this.patternAnalyzer=null,this.lastScrollTime=0,this.isScrollProtectionEnabled=!1,this.initialScrollHandled=!1,this.isScrolling=!1,this.lastScrollLeft=0,this.isResizing=!1,this.resizeDebounce=null,this.verticalLR=!1,this.handleScroll=e=>{if(this.comms.ready&&!this.isResizing){if(!this.initialScrollHandled){this.lastScrollLeft=Math.abs(this.doc().scrollLeft),this.initialScrollHandled=!0,this.reportProgress();return}this.isScrolling||(this.isScrolling=!0,this.wnd.requestAnimationFrame(()=>{this.reportProgress();let t=Math.abs(this.doc().scrollLeft),o=t-this.lastScrollLeft;if(this.lastScrollLeft=t,this.isScrollProtectionEnabled&&Math.abs(o)>5){let n=Date.now(),r=n-(this.lastScrollTime||n);if(this.patternAnalyzer&&this.patternAnalyzer.analyze(o>0?"down":"up",Math.abs(o),r)){let a=e.target&&"tagName"in e.target?{tagName:e.target.tagName}:null;this.comms?.send("content_protection",{type:"suspicious_scrolling",timestamp:Date.now(),scrollDelta:o,scrollDirection:o>0?"left":"right",targetElement:a})}this.lastScrollTime=n}this.comms.send("scroll",o),this.isScrolling=!1}))}}}doc(){return this.wnd.document.scrollingElement}scrollable(){return Math.max(0,this.doc().scrollWidth-this.wnd.innerWidth)}hasScrolledPast(e){let t=e.getBoundingClientRect(),o=this.wnd.innerWidth/2,n=this.wnd.innerWidth*ue.CENTER_TOLERANCE;return this.verticalLR?t.right<=o+n:t.left>=o-n}inCenterBand(e){let t=e.getBoundingClientRect(),o=this.wnd.innerWidth/2,n=this.wnd.innerWidth*ue.CENTER_TOLERANCE,r=o-n,a=o+n;return t.width===0?t.left<=a&&t.left>=r:Math.max(0,Math.min(t.right,a)-Math.max(t.left,r))/t.width>=ue.CENTER_TOLERANCE}fragmentStart(e){return e.getBoundingClientRect().left+Math.abs(this.doc().scrollLeft)}currentScrollExtent(){return{pos:Math.abs(this.doc().scrollLeft),size:this.wnd.innerWidth}}reportProgress(e){if(!this.comms.ready)return;let t=this.doc().scrollWidth,o=this.wnd.innerWidth,n=Math.max(1,t-o),r=Math.abs(this.doc().scrollLeft),a=Math.max(0,Math.min(1,r/n)),s=Math.max(0,Math.min(1,(r+o)/t));this.comms.send("progress",{start:a,end:s,fragmentId:e!==void 0?e:this.currentTimelineFragment(),visibleFragmentIds:this.sortedVisibleFragmentIds()})}enableScrollProtection(){this.patternAnalyzer||(this.patternAnalyzer=new ot(vi),this.isScrollProtectionEnabled=!0,this.comms?.log("Scroll protection enabled"))}mount(e,t){this.wnd=e,this.comms=t,this.initialScrollHandled=!1,this.lastScrollLeft=0,this.isResizing=!1,this.verticalLR=Lr(e),this.resizeDebounce&&(this.wnd.clearTimeout(this.resizeDebounce),this.resizeDebounce=null),e.navigator.epubReadingSystem&&(e.navigator.epubReadingSystem.layoutStyle="scrolling");let o=e.document.createElement("style");return o.dataset.readium="true",o.id=zh,o.textContent=`
        * {
            scrollbar-width: none;
        }
        body::-webkit-scrollbar {
            display: none;
        }
        html {
            overflow-x: auto !important;
            overflow-y: hidden !important;
        }
        `,e.document.head.appendChild(o),this.resizeObserver=new ResizeObserver(()=>{this.resizeDebounce&&this.wnd.clearTimeout(this.resizeDebounce),this.isResizing=!0,this.resizeDebounce=this.wnd.setTimeout(()=>{this.isResizing=!1,this.resizeDebounce=null,this.refreshFragmentStarts(),this.reportProgress()},50)}),this.resizeObserver.observe(e.document.body),e.addEventListener("scroll",this.handleScroll,{passive:!0}),t.register("force_webkit_recalc",Le.moduleName,()=>{Si(this.wnd);let n=this.doc().scrollLeft;this.verticalLR?this.doc().scrollLeft=n>1?n-1:n+1:this.doc().scrollLeft=n<-1?n+1:n-1,this.doc().scrollLeft=n}),t.register("go_progression",Le.moduleName,(n,r)=>{let a=n;if(a<0||a>1){t.send("error",{message:"go_progression must be given a position from 0.0 to 1.0"}),r(!1);return}this.wnd.requestAnimationFrame(()=>{let s=this.scrollable()*a;this.doc().scrollLeft=this.verticalLR?s:-s,this.reportProgress(this.fragmentFromGeometry()),H(this.wnd),r(!0)})}),t.register("go_id",Le.moduleName,(n,r)=>{let a=e.document.getElementById(n);if(!a){r(!1);return}this.wnd.requestAnimationFrame(()=>{this.doc().scrollLeft+=a.getBoundingClientRect().left-e.innerWidth/2;let s=n;this.reportProgress(this.timelineEntries.has(s)?s:this.nearestPrecedingTimelineEntry(a)),H(this.wnd),r(!0)})}),t.register("go_text",Le.moduleName,(n,r)=>{let a;Array.isArray(n)&&(n.length>1&&(a=n[1]),n=n[0]);let s=ge.deserialize(n),c=it(this.wnd.document,new B({href:e.location.href,type:"text/html",text:s,locations:a?new oe({otherLocations:new Map([["cssSelector",a]])}):void 0}));if(!c){r(!1);return}this.wnd.requestAnimationFrame(()=>{this.doc().scrollLeft+=c.getBoundingClientRect().left-e.innerWidth/2,this.reportProgress(this.nearestPrecedingTimelineEntry(c.startContainer)),H(this.wnd),r(!0)})}),t.register("go_start",Le.moduleName,(n,r)=>{if(this.doc().scrollLeft===0)return r(!1);this.doc().scrollLeft=0,this.reportProgress(this.firstFragmentIfReached()),r(!0)}),t.register("go_end",Le.moduleName,(n,r)=>{if(Math.abs(this.doc().scrollLeft)===this.scrollable())return r(!1);this.doc().scrollLeft=this.verticalLR?this.scrollable():-this.scrollable(),this.reportProgress(this.sortedFragmentIds[this.sortedFragmentIds.length-1]),r(!0)}),t.register(["go_next","go_prev"],Le.moduleName,(n,r)=>r(!1)),t.register("unfocus",Le.moduleName,(n,r)=>{H(this.wnd),r(!0)}),t.register("scroll_protection",Le.moduleName,(n,r)=>{this.enableScrollProtection(),r(!0)}),t.register("focus",Le.moduleName,(n,r)=>{this.reportProgress(),r(!0)}),t.register("first_visible_locator",Le.moduleName,(n,r)=>{let a=xt(e,!0);this.comms.send("first_visible_locator",a.serialize()),r(!0)}),t.register("timeline_entries",Le.moduleName,(n,r)=>{this.updateTimelineEntries(Array.isArray(n)?n:[],e),r(!0)}),t.log("CJKVerticalSnapper Mounted"),!0}unmount(e,t){return t.unregisterAll(Le.moduleName),this.resizeObserver.disconnect(),this.handleScroll&&e.removeEventListener("scroll",this.handleScroll),e.document.getElementById(zh)?.remove(),this.patternAnalyzer&&(this.patternAnalyzer.clear(),this.patternAnalyzer=null,this.isScrollProtectionEnabled=!1),this.timelineEntries.clear(),this.cachedFragmentIds=[],this.sortedFragmentIds=[],this.cachedFragmentStarts.clear(),t.log("CJKVerticalSnapper Unmounted"),!0}};Lh.moduleName="cjk_vertical_snapper";var Oh=Lh;var qr=["fixed_setup","decorator","peripherals","print_protection"],$r=["reflowable_setup","decorator","peripherals","column_snapper","scroll_snapper","cjk_vertical_snapper","print_protection"];var ki=new Map([mh,hh,Eh,nh,ah,Yr,Qc,ih,Oh,Fh].map(i=>[i.moduleName,i]));var ht=class{constructor(e=window,t=[]){this.loadedModules=[],this.wnd=e,this.comms=new Ji(e);let o=[...new Set(t)];if(o.length){if(typeof e>"u")throw Error("Loader is not in a web browser");e.parent!==e&&this.comms.log("Loader is probably in a frame"),this.loadedModules=o.map(n=>{let r=this.loadModule(n);if(r)return r.mount(this.wnd,this.comms),r}).filter(n=>n!==void 0)}}loadModule(e){let t=ki.get(e);return t===void 0?(this.comms.log(`Module "${name}" does not exist in the library`),t):new t}addModule(e){let t=this.loadModule(e);return!t||!t.mount(this.wnd,this.comms)?!1:(this.loadedModules.push(t),!0)}removeModule(e){let t=ki.get(e);if(t===void 0)return this.comms.log(`Module "${e}" does not exist in the library`),!1;let o=this.loadedModules.findIndex(n=>n instanceof t);return o<0?!1:(this.loadedModules[o].unmount(this.wnd,this.comms),this.loadedModules.splice(o,1),!0)}destroy(){this.comms.destroy(),this.loadedModules.forEach(e=>e.unmount(this.wnd,this.comms)),this.loadedModules=[]}};var Jr={type:"developer_tools",keyCombos:[{keyCode:73,meta:!0,alt:!0},{keyCode:73,ctrl:!0,shift:!0},{keyCode:74,meta:!0,alt:!0},{keyCode:74,ctrl:!0,shift:!0},{keyCode:85,meta:!0,alt:!0},{keyCode:67,meta:!0,alt:!0},{keyCode:67,meta:!0,shift:!0},{keyCode:67,ctrl:!0,shift:!0},{keyCode:65,meta:!0,alt:!0},{keyCode:84,meta:!0,shift:!0,alt:!0},{keyCode:67,shift:!0,alt:!0},{keyCode:123},{keyCode:123,shift:!0},{keyCode:123,ctrl:!0,shift:!0},{keyCode:123,meta:!0,alt:!0}]},Zr={type:"select_all",keyCombos:[{keyCode:65,meta:!0},{keyCode:65,ctrl:!0}]},Qr={type:"print",keyCombos:[{keyCode:80,meta:!0},{keyCode:80,ctrl:!0},{keyCode:80,meta:!0,shift:!0},{keyCode:80,ctrl:!0,shift:!0},{keyCode:80,meta:!0,alt:!0},{keyCode:80,ctrl:!0,alt:!0}]},ea={type:"save",keyCombos:[{keyCode:83,meta:!0},{keyCode:83,ctrl:!0}]};var ta=class{mergeKeyboardPeripherals(e,t=[]){let o=[],n=t.filter(r=>!["developer_tools","select_all","print","save"].includes(r.type));e.disableSelectAll&&o.push(Zr),e.disableSave&&o.push(ea),e.monitorDevTools&&o.push(Jr),e.protectPrinting?.disable&&o.push(Qr);for(let r of n){let a=r.keyCombos.filter(s=>!o.some(c=>c.keyCombos.some(l=>s.keyCode===l.keyCode&&s.ctrl===l.ctrl&&s.shift===l.shift&&s.alt===l.alt&&s.meta===l.meta)));a.length>0&&o.push({...r,keyCombos:a})}return o}},nn=class extends ta{goLeft(e=!1,t){this.readingProgression===O.ltr?this.goBackward(e,t):this.readingProgression===O.rtl&&this.goForward(e,t)}goRight(e=!1,t){this.readingProgression===O.ltr?this.goForward(e,t):this.readingProgression===O.rtl&&this.goBackward(e,t)}};var Mh=new Set(Object.values(L));function ia(i,e){return i===L.TextColor?typeof window<"u"&&"Highlight"in window:Mh.has(i)?!0:!!e?.[i]}function ro(i,e){let{style:t}=i;if(t.type===L.Template){let o=t;return{...i,style:{...o,element:Ah(o,i)}}}if(t.type&&e?.[t.type]){let o=e[t.type];return{...i,style:{type:L.Template,layout:o.layout,width:o.width,stylesheet:o.stylesheet,element:Ah(o,i)}}}return i}function Ah(i,e){return typeof i.element=="function"?i.element(e):i.element}function Qp(i,e){if(i.type!==e.type)return!1;if(i.type===L.Template){let n=i,r=e;return n.layout===r.layout&&n.width===r.width&&n.stylesheet===r.stylesheet}let t=i,o=e;return t.tint===o.tint&&t.layout===o.layout&&t.width===o.width&&(t.enforceContrast??!0)===(o.enforceContrast??!0)&&(t.expand??0)===(o.expand??0)}function oa(i,e){return i.locator.href===e.locator.href&&JSON.stringify(i.locator.locations?.serialize?.()??i.locator.locations)===JSON.stringify(e.locator.locations?.serialize?.()??e.locator.locations)&&JSON.stringify(i.locator.text??null)===JSON.stringify(e.locator.text??null)&&Qp(i.style,e.style)&&JSON.stringify(i.extras??null)===JSON.stringify(e.extras??null)}var eg=1e4,Vt=class{constructor(e,t){this.registry=new Map,this._ready=!1,this.listenerBuffer=[],this.handler=this.handle.bind(this),this.wnd=e,this.origin=t;try{this.channelId=window.crypto.randomUUID()}catch{this.channelId=fi()}this.gc=setInterval(()=>{this.registry.forEach((o,n)=>{performance.now()-o.time>eg&&(console.warn(n,"event for",o.key,"was never handled!"),this.registry.delete(n))})},5e3),window.addEventListener("message",this.handler),this.send("_ping",void 0)}set listener(e){this.listenerBuffer.length>0&&this.listenerBuffer.forEach(t=>e(t[0],t[1])),this.listenerBuffer=[],this._listener=e}clearListener(){typeof this._listener=="function"&&(this._listener=void 0)}halt(){this._ready=!1,window.removeEventListener("message",this.handler),clearInterval(this.gc),this._listener=void 0,this.registry.clear()}resume(){window.addEventListener("message",this.handler),this._ready=!0}handle(e){let t=e.data;if(!t._readium){console.warn("Ignoring",t);return}if(t._channel===this.channelId)switch(t.key){case"_ack":{if(!t.id)return;let o=this.registry.get(t.id);if(!o)return;this.registry.delete(t.id),o.cb(!!t.data);return}case"_pong":this._ready=!0;default:{if(!this.ready)return;typeof this._listener=="function"?this._listener(t.key,t.data):this.listenerBuffer.push([t.key,t.data])}}}get ready(){return this._ready}send(e,t,o,n=!1,r=[]){let a=fi();return o&&this.registry.set(a,{cb:o,time:performance.now(),key:e}),this.wnd.postMessage({_readium:vt,_channel:this.channelId,id:a,data:t,key:e,strict:n},"/",r),a}};var Nh=()=>typeof navigator>"u"?"":navigator.userAgent||"",Ih=()=>typeof navigator>"u"?void 0:navigator.userAgentData||void 0,rn=class{constructor(){let e=Ih(),t=Nh(),o=r=>(typeof r=="string"||typeof r=="number")&&r?String(r).replace(/_/g,".").split(".").map(a=>parseInt(a)||0):[],n=(r="")=>{if(!r)return[];let a=new RegExp("^.*"+r+"[ :\\/]?(\\d+([\\._]\\d+)*).*$");return a.test(t)?o(t.replace(a,"$1")):[]};this.OS=(r=>(/(macOS|Mac OS X)/.test(t)?(/\(iP(hone|od touch);/.test(t)&&(r.iOS=n("CPU (?:iPhone )?OS ")),/\(iPad;/.test(t)?r.iOS=r.iPadOS=n("CPU (?:iPhone )?OS "):/(macOS|Mac OS X) \d/.test(t)&&(document.ontouchend!==void 0?r.iOS=r.iPadOS=n():r.macOS=n("(?:macOS|Mac OS X) "))):/Windows( NT)? \d/.test(t)?r.Windows=(a=>a[0]!==6||!a[1]?a:a[1]===1?[7]:a[1]===2?[8]:[8,1])(n("Windows(?: NT)?")):/Android \d/.test(t)?r.Android=n("Android"):/CrOS/.test(t)?r.ChromeOS=n():/X11;/.test(t)&&(r.Linux=n()),r))({}),e&&e.getHighEntropyValues(["architecture","model","platform","platformVersion","uaFullVersion"]).then(r=>(a=>{let s=r.platform,c=r.platformVersion;if(!(!s||!c)){if(/^i(OS|P(hone|od touch))$/.test(s))a.iOS=o(c);else if(/^iPad(OS)?$/.test(s))a.iOS=a.iPadOS=o(c);else if(/^(macOS|(Mac )?OS X|Mac(Intel)?)$/.test(s))document.ontouchend!==void 0?a.iOS=a.iPadOS=o():a.macOS=o(c);else if(/^(Microsoft )?Windows$/.test(s))a.Windows=o(c);else if(/^(Google )?Android$/.test(s))a.Android=o(c);else if(/^((Google )?Chrome OS|CrOS)$/.test(s))a.ChromeOS=o(c);else if(/^(Linux|Ubuntu|X11)$/.test(s))a.Linux=o(c);else return;Object.keys(this.OS).forEach(l=>delete this.OS[l]),Object.assign(this.OS,a)}})({})),this.UA=(r=>{let a=!1;if(e&&Array.isArray(e.brands)){let s=e.brands.reduce((c,l)=>(c[l.brand]=[l.version*1],c),{});s["Google Chrome"]?(a=!0,r.Blink=r.Chromium=s.Chromium||[],r.Chrome=s["Google Chrome"]):s["Microsoft Edge"]?(a=!0,r.Blink=r.Chromium=s.Chromium||[],r.Edge=s["Microsoft Edge"]):s.Opera&&(a=!0,r.Blink=r.Chromium=s.Chromium||[],r.Opera=s.Opera)}return a||(/ Gecko\/\d/.test(t)?(r.Gecko=n("rv"),/ Waterfox\/\d/.test(t)?r.Waterfox=n("Waterfox"):/ Firefox\/\d/.test(t)&&(r.Firefox=n("Firefox"))):/ Edge\/\d/.test(t)?(r.EdgeHTML=n("Edge"),r.Edge=r.EdgeHTML):/ Chrom(ium|e)\/\d/.test(t)?(r.Blink=r.Chromium=(s=>s[0]?s:n("Chrome"))(n("Chromium")),/ EdgA?\/\d/.test(t)?r.Edge=(s=>s[0]?s:n("Edg"))(n("EdgA")):/ OPR\/\d/.test(t)?r.Opera=n("OPR"):/ Vivaldi\/\d/.test(t)?r.Vivaldi=n("Vivaldi"):/ Silk\/\d/.test(t)?r.Silk=n("Silk"):/ UCBrowser\/\d/.test(t)?r.UCBrowser=n("UCBrowser"):/ Phoebe\/\d/.test(t)?r.Phoebe=n("Phoebe"):r.Chrome=(s=>s[0]?s:r.Chromium)(n("Chrome"))):/ AppleWebKit\/\d/.test(t)?(r.WebKit=n("AppleWebKit"),/ CriOS \d/.test(t)?r.Chrome=n("CriOS"):/ FxiOS \d/.test(t)?r.Firefox=n("FxiOS"):/ EdgiOS\/\d/.test(t)?r.Edge=n("EdgiOS"):/ Version\/\d/.test(t)&&(r.Safari=n("Version"))):/ Trident\/\d/.test(t)&&(r.Trident=n("Trident"),r.InternetExplorer=(s=>s[0]?s:n("MSIE"))(n("rv")))),/[\[; ]FB(AN|_IAB)\//.test(t)&&(r.Facebook=n("FBAV")),/ Line\/\d/.test(t)&&(r.LINE=n("Line")),r})({}),this.Env={get:()=>[this.OS,this.UA].reduce((r,a)=>{for(let s in a)a[s]&&r.push(s);return r},[])}}},na=class extends rn{get iOSRequest(){let e=Ih(),t=Nh();if(this.OS.iOS&&!this.OS.iPadOS)return"mobile";if(this.OS.iPadOS)return/\(iPad;/.test(t)||e&&/^iPad(OS)?$/.test(e.platform)?"mobile":"desktop"}},Ge=new rn,Ve=new na;var Ci=class{constructor(e,t){this.config=e,this.onUpdate=t,this.unsubs=[],this.conditionValues=new Map}setup(){let e=!0;this.config.forEach(t=>t.keyCombos.forEach(o=>{if(o.condition){let n=o.condition.subscribe(r=>{this.conditionValues.set(o,r),e||this.onUpdate(this.buildSerializable())});this.unsubs.push(n)}})),e=!1,this.onUpdate(this.buildSerializable())}buildSerializable(){return this.config.map(e=>({...e,keyCombos:e.keyCombos.filter(t=>!t.condition||this.conditionValues.get(t)===!0).map(({condition:t,...o})=>o)})).filter(e=>e.keyCombos.length>0)}destroy(){this.unsubs.forEach(e=>e()),this.unsubs=[],this.conditionValues.clear()}};var ra,Uh;function Dh(){if(Uh)return ra;Uh=1;function i(n){if(typeof n!="string")throw new TypeError("Path must be a string. Received "+JSON.stringify(n))}function e(n,r){for(var a="",s=0,c=-1,l=0,h,d=0;d<=n.length;++d){if(d<n.length)h=n.charCodeAt(d);else{if(h===47)break;h=47}if(h===47){if(!(c===d-1||l===1))if(c!==d-1&&l===2){if(a.length<2||s!==2||a.charCodeAt(a.length-1)!==46||a.charCodeAt(a.length-2)!==46){if(a.length>2){var u=a.lastIndexOf("/");if(u!==a.length-1){u===-1?(a="",s=0):(a=a.slice(0,u),s=a.length-1-a.lastIndexOf("/")),c=d,l=0;continue}}else if(a.length===2||a.length===1){a="",s=0,c=d,l=0;continue}}r&&(a.length>0?a+="/..":a="..",s=2)}else a.length>0?a+="/"+n.slice(c+1,d):a=n.slice(c+1,d),s=d-c-1;c=d,l=0}else h===46&&l!==-1?++l:l=-1}return a}function t(n,r){var a=r.dir||r.root,s=r.base||(r.name||"")+(r.ext||"");return a?a===r.root?a+s:a+n+s:s}var o={resolve:function(){for(var n="",r=!1,a,s=arguments.length-1;s>=-1&&!r;s--){var c;s>=0?c=arguments[s]:(a===void 0&&(a=process.cwd()),c=a),i(c),c.length!==0&&(n=c+"/"+n,r=c.charCodeAt(0)===47)}return n=e(n,!r),r?n.length>0?"/"+n:"/":n.length>0?n:"."},normalize:function(n){if(i(n),n.length===0)return".";var r=n.charCodeAt(0)===47,a=n.charCodeAt(n.length-1)===47;return n=e(n,!r),n.length===0&&!r&&(n="."),n.length>0&&a&&(n+="/"),r?"/"+n:n},isAbsolute:function(n){return i(n),n.length>0&&n.charCodeAt(0)===47},join:function(){if(arguments.length===0)return".";for(var n,r=0;r<arguments.length;++r){var a=arguments[r];i(a),a.length>0&&(n===void 0?n=a:n+="/"+a)}return n===void 0?".":o.normalize(n)},relative:function(n,r){if(i(n),i(r),n===r||(n=o.resolve(n),r=o.resolve(r),n===r))return"";for(var a=1;a<n.length&&n.charCodeAt(a)===47;++a);for(var s=n.length,c=s-a,l=1;l<r.length&&r.charCodeAt(l)===47;++l);for(var h=r.length,d=h-l,u=c<d?c:d,m=-1,p=0;p<=u;++p){if(p===u){if(d>u){if(r.charCodeAt(l+p)===47)return r.slice(l+p+1);if(p===0)return r.slice(l+p)}else c>u&&(n.charCodeAt(a+p)===47?m=p:p===0&&(m=0));break}var g=n.charCodeAt(a+p),f=r.charCodeAt(l+p);if(g!==f)break;g===47&&(m=p)}var y="";for(p=a+m+1;p<=s;++p)(p===s||n.charCodeAt(p)===47)&&(y.length===0?y+="..":y+="/..");return y.length>0?y+r.slice(l+m):(l+=m,r.charCodeAt(l)===47&&++l,r.slice(l))},_makeLong:function(n){return n},dirname:function(n){if(i(n),n.length===0)return".";for(var r=n.charCodeAt(0),a=r===47,s=-1,c=!0,l=n.length-1;l>=1;--l)if(r=n.charCodeAt(l),r===47){if(!c){s=l;break}}else c=!1;return s===-1?a?"/":".":a&&s===1?"//":n.slice(0,s)},basename:function(n,r){if(r!==void 0&&typeof r!="string")throw new TypeError('"ext" argument must be a string');i(n);var a=0,s=-1,c=!0,l;if(r!==void 0&&r.length>0&&r.length<=n.length){if(r.length===n.length&&r===n)return"";var h=r.length-1,d=-1;for(l=n.length-1;l>=0;--l){var u=n.charCodeAt(l);if(u===47){if(!c){a=l+1;break}}else d===-1&&(c=!1,d=l+1),h>=0&&(u===r.charCodeAt(h)?--h===-1&&(s=l):(h=-1,s=d))}return a===s?s=d:s===-1&&(s=n.length),n.slice(a,s)}else{for(l=n.length-1;l>=0;--l)if(n.charCodeAt(l)===47){if(!c){a=l+1;break}}else s===-1&&(c=!1,s=l+1);return s===-1?"":n.slice(a,s)}},extname:function(n){i(n);for(var r=-1,a=0,s=-1,c=!0,l=0,h=n.length-1;h>=0;--h){var d=n.charCodeAt(h);if(d===47){if(!c){a=h+1;break}continue}s===-1&&(c=!1,s=h+1),d===46?r===-1?r=h:l!==1&&(l=1):r!==-1&&(l=-1)}return r===-1||s===-1||l===0||l===1&&r===s-1&&r===a+1?"":n.slice(r,s)},format:function(n){if(n===null||typeof n!="object")throw new TypeError('The "pathObject" argument must be of type Object. Received type '+typeof n);return t("/",n)},parse:function(n){i(n);var r={root:"",dir:"",base:"",ext:"",name:""};if(n.length===0)return r;var a=n.charCodeAt(0),s=a===47,c;s?(r.root="/",c=1):c=0;for(var l=-1,h=0,d=-1,u=!0,m=n.length-1,p=0;m>=c;--m){if(a=n.charCodeAt(m),a===47){if(!u){h=m+1;break}continue}d===-1&&(u=!1,d=m+1),a===46?l===-1?l=m:p!==1&&(p=1):l!==-1&&(p=-1)}return l===-1||d===-1||p===0||p===1&&l===d-1&&l===h+1?d!==-1&&(h===0&&s?r.base=r.name=n.slice(1,d):r.base=r.name=n.slice(h,d)):(h===0&&s?(r.name=n.slice(1,l),r.base=n.slice(1,d)):(r.name=n.slice(h,l),r.base=n.slice(h,d)),r.ext=n.slice(l,d)),h>0?r.dir=n.slice(0,h-1):s&&(r.dir="/"),r},sep:"/",delimiter:":",win32:null,posix:null};return o.posix=o,ra=o,ra}var aa=Dh();function Rt(i){let e=i.languages?.[0]?.toLowerCase(),t=i.readingProgression;if(e){if(e.startsWith("zh")||e.startsWith("ja")||e.startsWith("ko"))return t===O.rtl?"cjk-vertical":"cjk-horizontal";if(e.startsWith("mn-mong"))return"mongolian-vertical";if(e.startsWith("ar")||e.startsWith("fa")||e.startsWith("he"))return"rtl"}return"ltr"}var tg={description:"Attempts to filter out paragraphs that are implicitly headings or part of headers",scope:"RS",value:"readium-experimentalHeaderFiltering-on"},ig={description:"Attempts to filter out elements that are sized using viewport units and should not be scaled directly e.g. tables, images, iframes, etc.",scope:"RS",value:"readium-experimentalZoom-on"},Hh={experimentalHeaderFiltering:tg,experimentalZoom:ig};var an=Hh;var Pt=(i=>(i.start="start",i.left="left",i.right="right",i.justify="justify",i))(Pt||{}),Kt={range:[0,100],step:1},Yt={range:[.7,4],step:.05},Xt={range:[100,1e3],step:100},qt={range:[50,250],step:10},sa={range:[0,1],step:.125},la={range:[1,2.5],step:.1},$t={range:[20,100],step:1},ca={range:[0,3],step:.25},ha={range:[0,3],step:.25},da={range:[0,2],step:.125};var ao=class{constructor(){}toFlag(e){return`readium-${e}-on`}toUnitless(e){return e.toString()}toPercentage(e,t=!1){return t||e>0&&e<=1?`${Math.round(e*100)}%`:`${e}%`}toVw(e){let t=Math.round(e*100);return`${Math.min(t,100)}vw`}toVh(e){let t=Math.round(e*100);return`${Math.min(t,100)}vh`}toPx(e){return`${e}px`}toRem(e){return`${e}rem`}};function Wh(i,e){return i==null||e==null||i<=e?i:void 0}function Bh(i,e){return i==null||e==null||i>=e?i:void 0}function fe(i){return typeof i=="string"?i:i===null?null:void 0}function J(i){return typeof i=="boolean"||i==null?i:void 0}function sn(i,e){if(i!==void 0)return i===null?null:e[i]!==void 0?i:void 0}function Et(i){return typeof i=="boolean"||typeof i=="number"&&i>=0?i:i===null?null:void 0}function N(i){if(i!==void 0)return i===null?null:i<0?void 0:i}function Tt(i,e){if(i===void 0)return;if(i===null)return null;let t=Math.min(...e),o=Math.max(...e);return i>=t&&i<=o?i:void 0}function ln(i,e){return i===void 0?e:i}function jh(i){if(i!==void 0)return i===null?null:i.filter(e=>e in an)}var re=class{constructor({initialValue:e=null,effectiveValue:t,isEffective:o,onChange:n}){this._value=e,this._effectiveValue=t,this._isEffective=o,this._onChange=n}set value(e){this._value=e,this._onChange(this._value)}get value(){return this._value}get effectiveValue(){return this._effectiveValue}get isEffective(){return this._isEffective}clear(){this._value=null}},Oe=class extends re{set value(e){this._value=e,this._onChange(this._value)}get value(){return this._value}get effectiveValue(){return this._effectiveValue}get isEffective(){return this._isEffective}clear(){this._value=null}toggle(){this._value=!this._value,this._onChange(this._value)}},cn=class extends re{constructor({initialValue:e=null,effectiveValue:t,isEffective:o,onChange:n,supportedValues:r}){super({initialValue:e,effectiveValue:t,isEffective:o,onChange:n}),this._supportedValues=r}set value(e){if(e&&!this._supportedValues.includes(e))throw new Error(`Value '${String(e)}' is not in the supported values for this preference.`);this._value=e,this._onChange(this._value)}get value(){return this._value}get effectiveValue(){return this._effectiveValue}get isEffective(){return this._isEffective}get supportedValues(){return this._supportedValues}clear(){this._value=null}},me=class extends re{constructor({initialValue:e=null,effectiveValue:t,isEffective:o,onChange:n,supportedRange:r,step:a}){super({initialValue:e,effectiveValue:t,isEffective:o,onChange:n}),this._supportedRange=r,this._step=a,this._decimals=this._step.toString().includes(".")?this._step.toString().split(".")[1].length:0}set value(e){if(e&&(e<this._supportedRange[0]||e>this._supportedRange[1]))throw new Error(`Value '${String(e)}' is out of the supported range for this preference.`);this._value=e,this._onChange(this._value)}get value(){return this._value}get effectiveValue(){return this._effectiveValue}get isEffective(){return this._isEffective}get supportedRange(){return this._supportedRange}get step(){return this._step}increment(){this._value&&this._value<this._supportedRange[1]&&(this._value=Math.min(Math.round((this._value+this._step)*10**this._decimals)/10**this._decimals,this._supportedRange[1]),this._onChange(this._value))}decrement(){this._value&&this._value>this._supportedRange[0]&&(this._value=Math.max(Math.round((this._value-this._step)*10**this._decimals)/10**this._decimals,this._supportedRange[0]),this._onChange(this._value))}format(e){return e.toString()}clear(){this._value=null}};var ua="";function og(i){ua=i}var Vh=i=>{if("blob"in i&&i.blob.type)return i.blob.type;if(i.as==="script")return"text/javascript";if(i.as==="link"&&"url"in i){let e=i.url.toLowerCase();if(e.endsWith(".css"))return"text/css";if([".js",".mjs",".cjs"].some(t=>e.endsWith(t)))return"text/javascript"}},Kh=(i,e)=>{e.attributes&&Object.entries(e.attributes).forEach(([t,o])=>{t==="type"||t==="rel"||t==="href"||t==="src"||o!=null&&(typeof o=="boolean"?o&&i.setAttribute(t,""):i.setAttribute(t,o))})},ng=(i,e,t)=>{let o=i.createElement("script");o.setAttribute("nonce",ua),o.dataset.readium="true",e.id&&(o.id=e.id);let n=e.type||Vh(e);return n&&(o.type=n),Kh(o,e),o.src=t,o},Gh=(i,e,t)=>{let o=i.createElement("link");o.dataset.readium="true",e.id&&(o.id=e.id),e.rel&&(o.rel=e.rel);let n=e.type||Vh(e);return n&&(o.type=n),Kh(o,e),o.href=t,o},hn=class{constructor(e){this.blobStore=new Map,this.createdBlobUrls=new Set,this.allowedDomains=[],this.injectableIdCounter=0,this.allowedDomains=(e.allowedDomains||[]).map(t=>{try{return new URL(t),t}catch{throw new Error(`Invalid allowed domain: "${t}". Must be a valid URL (e.g., "https://fonts.googleapis.com").`)}}),this.rules=e.rules.map(t=>{let o={...t};return t.prepend&&(o.prepend=t.prepend.map(n=>({...n,id:n.id||`injectable-${this.injectableIdCounter++}`})).reverse()),t.append&&(o.append=t.append.map(n=>({...n,id:n.id||`injectable-${this.injectableIdCounter++}`}))),o})}dispose(){for(let e of this.createdBlobUrls)try{URL.revokeObjectURL(e)}catch(t){console.warn("Failed to revoke blob URL:",e,t)}this.createdBlobUrls.clear()}getAllowedDomains(){return[...this.allowedDomains]}async injectForDocument(e,t){for(let o of this.rules)this.matchesRule(o,t)&&await this.applyRule(e,o)}matchesRule(e,t){let o=t.href;return e.resources.some(n=>n instanceof RegExp?n.test(o):o===n)}async getOrCreateBlobUrl(e){let t=e.id;if(this.blobStore.has(t)){let o=this.blobStore.get(t);return o.refCount++,o.url}if("blob"in e){let o=URL.createObjectURL(e.blob);return this.blobStore.set(t,{url:o,refCount:1}),this.createdBlobUrls.add(o),o}throw new Error("Resource must have a blob property")}async releaseBlobUrl(e){if(!this.createdBlobUrls.has(e))return;let t=Array.from(this.blobStore.values()).find(o=>o.url===e);if(t&&(t.refCount--,t.refCount<=0)){URL.revokeObjectURL(e),this.createdBlobUrls.delete(e);for(let[o,n]of this.blobStore.entries())if(n.url===e){this.blobStore.delete(o);break}}}async getResourceUrl(e,t){if("url"in e){let o=new URL(e.url,t.baseURI).toString();if(!this.isValidUrl(o,t))throw new Error(`Invalid URL: Only HTTPS, data:, blob:, or localhost HTTP URLs are allowed. Got: ${e.url}`);return o}else return this.getOrCreateBlobUrl(e)}createPreloadLink(e,t,o){if(t.as!=="link"||t.rel!=="preload")return;let n={...t,rel:"preload",attributes:{...t.attributes,as:t.as}},r=Gh(e,n,o);e.head.appendChild(r)}createElement(e,t,o){if(t.as==="script")return ng(e,t,o);if(t.as==="link")return Gh(e,t,o);throw new Error(`Unsupported element type: ${t.as}`)}async applyRule(e,t){let o=[],n=t.prepend?t.prepend.filter(a=>!a.condition||a.condition(e)):[],r=t.append?t.append.filter(a=>!a.condition||a.condition(e)):[];try{for(let a of n)await this.processInjectable(a,e,o,"prepend");for(let a of r)await this.processInjectable(a,e,o,"append")}catch(a){for(let{element:s,url:c}of o)try{s.remove(),await this.releaseBlobUrl(c)}catch(l){console.error("Error during cleanup:",l)}throw a}}async processInjectable(e,t,o,n){let r=e.target==="body"?t.body:t.head;if(!r)return;let a=null;try{if(a=await this.getResourceUrl(e,t),e.rel==="preload"&&"url"in e)this.createPreloadLink(t,e,a);else{let s=this.createElement(t,e,a);o.push({element:s,url:a}),n==="prepend"?r.prepend(s):r.append(s)}}catch(s){throw console.error("Failed to process resource:",s),a&&"blob"in e&&await this.releaseBlobUrl(a),s}}isValidUrl(e,t){try{let o=new URL(e,t.baseURI);if(o.protocol==="data:"||o.protocol==="blob:"&&this.createdBlobUrls.has(e))return!0;if(this.allowedDomains.length>0){let n=o.origin;return this.allowedDomains.some(r=>{let a=new URL(r).origin;return n===a})}return!1}catch{return!1}}};var dn=i=>i.replace(/\/\/.*/g,"").replace(/\/\*[\s\S]*?\*\//g,"").replace(/\n/g,"").replace(/\s+/g," "),so=i=>i.replace(/\/\*(?:(?!\*\/)[\s\S])*\*\/|[\r\n\t]+/g,"").replace(/ {2,}/g," ");var Yh='!function(t,e){"object"==typeof exports&&"object"==typeof module?module.exports=e():"function"==typeof define&&define.amd?define([],e):"object"==typeof exports?exports._readium_cssSelectorGenerator=e():t._readium_cssSelectorGenerator=e()}(self,(()=>(()=>{"use strict";var t={d:(e,n)=>{for(var o in n)t.o(n,o)&&!t.o(e,o)&&Object.defineProperty(e,o,{enumerable:!0,get:n[o]})},o:(t,e)=>Object.prototype.hasOwnProperty.call(t,e),r:t=>{"undefined"!=typeof Symbol&&Symbol.toStringTag&&Object.defineProperty(t,Symbol.toStringTag,{value:"Module"}),Object.defineProperty(t,"__esModule",{value:!0})}},e={};function n(t){return"object"==typeof t&&null!==t&&t.nodeType===Node.ELEMENT_NODE}t.r(e),t.d(e,{_readium_cssSelectorGenerator:()=>Z,default:()=>tt,getCssSelector:()=>X});const o={NONE:"",DESCENDANT:" ",CHILD:" > "},r={id:"id",class:"class",tag:"tag",attribute:"attribute",nthchild:"nthchild",nthoftype:"nthoftype"},i="_readium_cssSelectorGenerator";function c(t="unknown problem",...e){console.warn(`${i}: ${t}`,...e)}const s={selectors:[r.id,r.class,r.tag,r.attribute],includeTag:!1,whitelist:[],blacklist:[],combineWithinSelector:!0,combineBetweenSelectors:!0,root:null,maxCombinations:Number.POSITIVE_INFINITY,maxCandidates:Number.POSITIVE_INFINITY,useScope:!1};function u(t){return t instanceof RegExp}function l(t){return["string","function"].includes(typeof t)||u(t)}function a(t){return Array.isArray(t)?t.filter(l):[]}function f(t){const e=[Node.DOCUMENT_NODE,Node.DOCUMENT_FRAGMENT_NODE,Node.ELEMENT_NODE];return function(t){return t instanceof Node}(t)&&e.includes(t.nodeType)}function d(t,e){if(f(t))return t.contains(e)||c("element root mismatch","Provided root does not contain the element. This will most likely result in producing a fallback selector using element\'s real root node. If you plan to use the selector using provided root (e.g. `root.querySelector`), it will not work as intended."),t;const n=e.getRootNode({composed:!1});return f(n)?(n!==document&&c("shadow root inferred","You did not provide a root and the element is a child of Shadow DOM. This will produce a selector using ShadowRoot as a root. If you plan to use the selector using document as a root (e.g. `document.querySelector`), it will not work as intended."),n):S(e)}function m(t){return"number"==typeof t?t:Number.POSITIVE_INFINITY}function p(t=[]){const[e=[],...n]=t;return 0===n.length?e:n.reduce(((t,e)=>t.filter((t=>e.includes(t)))),e)}function g(t){const e=t.map((t=>{if(u(t))return e=>t.test(e);if("function"==typeof t)return e=>{const n=t(e);return"boolean"!=typeof n?(c("pattern matcher function invalid","Provided pattern matching function does not return boolean. It\'s result will be ignored.",t),!1):n};if("string"==typeof t){const e=new RegExp("^"+t.replace(/[|\\\\{}()[\\]^$+?.]/g,"\\\\$&").replace(/\\*/g,".+")+"$");return t=>e.test(t)}return c("pattern matcher invalid","Pattern matching only accepts strings, regular expressions and/or functions. This item is invalid and will be ignored.",t),()=>!1}));return t=>e.some((e=>e(t)))}function h(t,e,n){const o=Array.from(d(n,t[0]).querySelectorAll(e));return o.length===t.length&&t.every((t=>o.includes(t)))}function y(t,e){e=null!=e?e:S(t);const o=[];let r=t;for(;n(r)&&r!==e;)o.push(r),r=r.parentElement;return o}function b(t,e){return p(t.map((t=>y(t,e))))}function S(t){return t.ownerDocument.querySelector(":root")}const N=", ",v=new RegExp(["^$","\\\\s"].join("|")),E=new RegExp(["^$"].join("|")),x=[r.nthoftype,r.tag,r.id,r.class,r.attribute,r.nthchild],w=g(["class","id","ng-*"]);function I({name:t}){return`[${t}]`}function T({name:t,value:e}){return`[${t}=\'${e}\']`}function O({nodeName:t,nodeValue:e}){return{name:F(t),value:F(null!=e?e:void 0)}}function C(t){const e=Array.from(t.attributes).filter((e=>function({nodeName:t,nodeValue:e},n){const o=n.tagName.toLowerCase();return!(["input","option"].includes(o)&&"value"===t||"src"===t&&(null==e?void 0:e.startsWith("data:"))||w(t))}(e,t))).map(O);return[...e.map(I),...e.map(T)]}function j(t){var e;return(null!==(e=t.getAttribute("class"))&&void 0!==e?e:"").trim().split(/\\s+/).filter((t=>!E.test(t))).map((t=>`.${F(t)}`))}function A(t){var e;const n=null!==(e=t.getAttribute("id"))&&void 0!==e?e:"",o=`#${F(n)}`,r=t.getRootNode({composed:!1});return!v.test(n)&&h([t],o,r)?[o]:[]}function R(t){var e;const n=null===(e=t.parentElement)||void 0===e?void 0:e.children;if(n)for(let e=0;e<n.length;e++)if(n[e]===t)return[`:nth-child(${String(e+1)})`];return[]}function $(t){return[F(t.tagName.toLowerCase())]}function D(t){const e=[...new Set((n=t.map($),[].concat(...n)))];var n;return 0===e.length||e.length>1?[]:[e[0]]}function k(t){const e=D([t])[0],n=t.parentElement;if(n){const o=Array.from(n.children).filter((t=>t.tagName.toLowerCase()===e)),r=o.indexOf(t);if(r>-1)return[`${e}:nth-of-type(${String(r+1)})`]}return[]}function*P(t=[],{maxResults:e=Number.POSITIVE_INFINITY}={}){let n=0,o=L(1);for(;o.length<=t.length&&n<e;){n+=1;const e=o.map((e=>t[e]));yield e,o=_(o,t.length-1)}}function _(t=[],e=0){const n=t.length;if(0===n)return[];const o=[...t];o[n-1]+=1;for(let t=n-1;t>=0;t--)if(o[t]>e){if(0===t)return L(n+1);o[t-1]++,o[t]=o[t-1]+1}return o[n-1]>e?L(n+1):o}function L(t=1){return Array.from(Array(t).keys())}const M=":".charCodeAt(0).toString(16).toUpperCase(),V=/[ !"#$%&\'()\\[\\]{|}<>*+,./;=?@^`~\\\\]/;function F(t=""){return CSS?CSS.escape(t):function(t=""){return t.split("").map((t=>":"===t?`\\\\${M} `:V.test(t)?`\\\\${t}`:escape(t).replace(/%/g,"\\\\"))).join("")}(t)}const Y={tag:D,id:function(t){return 0===t.length||t.length>1?[]:A(t[0])},class:function(t){return p(t.map(j))},attribute:function(t){return p(t.map(C))},nthchild:function(t){return p(t.map(R))},nthoftype:function(t){return p(t.map(k))}},G={tag:$,id:A,class:j,attribute:C,nthchild:R,nthoftype:k};function W(t){return t.includes(r.tag)||t.includes(r.nthoftype)?[...t]:[...t,r.tag]}function*q(t,e){const n={};for(const o of t){const t=e[o];t&&t.length>0&&(n[o]=t)}for(const t of function*(t={}){const e=Object.entries(t);if(0===e.length)return;const n=[{index:e.length-1,partial:{}}];for(;n.length>0;){const t=n.pop();if(!t)break;const{index:o,partial:r}=t;if(o<0){yield r;continue}const[i,c]=e[o];for(let t=c.length-1;t>=0;t--)n.push({index:o-1,partial:Object.assign(Object.assign({},r),{[i]:c[t]})})}}(n))yield B(t)}function B(t={}){const e=[...x];return t[r.tag]&&t[r.nthoftype]&&e.splice(e.indexOf(r.tag),1),e.map((e=>{return(o=t)[n=e]?o[n].join(""):"";var n,o})).join("")}function H(t,e){return[...t.map((t=>e+o.DESCENDANT+t)),...t.map((t=>e+o.CHILD+t))]}function*U(t,e,n="",o){const r=function*(t,e){const n=new Set,o=function(t,e){const{blacklist:n,whitelist:o,combineWithinSelector:r,maxCombinations:i}=e,c=g(n),s=g(o);return function(t){const{selectors:e,includeTag:n}=t,o=[...e];return n&&!o.includes("tag")&&o.push("tag"),o}(e).reduce(((e,n)=>{const o=function(t,e){return(0,Y[e])(t)}(t,n),u=function(t=[],e,n){return t.filter((t=>n(t)||!e(t)))}(o,c,s),l=function(t=[],e){return t.sort(((t,n)=>{const o=e(t),r=e(n);return o&&!r?-1:!o&&r?1:0}))}(u,s);return e[n]=r?Array.from(P(l,{maxResults:i})):l.map((t=>[t])),e}),{})}(t,e);for(const t of function*(t,e){for(const n of function(t){const{selectors:e,combineBetweenSelectors:n,includeTag:o,maxCandidates:r}=t,i=n?function(t=[],{maxResults:e=Number.POSITIVE_INFINITY}={}){return Array.from(P(t,{maxResults:e}))}(e,{maxResults:r}):e.map((t=>[t]));return o?i.map(W):i}(e))yield*q(n,t)}(o,e))n.has(t)||(n.add(t),yield t)}(t,o);for(const o of function*(t,e){if(""===e)yield*t;else for(const n of t)yield*H([n],e)}(r,n))h(t,o,e)&&(yield o)}function*z(t,e,n="",o){if(0===t.length)return null;const r=[t.length>1?t:[],...b(t,e).map((t=>[t]))];for(const t of r)for(const r of U(t,e,n,o))yield{foundElements:t,selector:r}}function J(t){return{value:t,include:!1}}function K({selectors:t,operator:e}){let n=[...x];t[r.tag]&&t[r.nthoftype]&&(n=n.filter((t=>t!==r.tag)));let o="";return n.forEach((e=>{var n;(null!==(n=t[e])&&void 0!==n?n:[]).forEach((({value:t,include:e})=>{e&&(o+=t)}))})),e+o}function Q(t,e){return t.map((t=>function(t,e){return[e?":scope":":root",...y(t,e).reverse().map((t=>{var e;const n=function(t,e,n=o.NONE){const r={};return e.forEach((e=>{Reflect.set(r,e,function(t,e){return G[e](t)}(t,e).map(J))})),{element:t,operator:n,selectors:r}}(t,[r.nthchild],o.CHILD);return(null!==(e=n.selectors.nthchild)&&void 0!==e?e:[]).forEach((t=>{t.include=!0})),n})).map(K)].join("")}(t,e))).join(N)}function X(t,e={}){return Z(t,Object.assign(Object.assign({},e),{maxResults:1})).next().value}function*Z(t,e={}){var o;const i=function(t){(t instanceof NodeList||t instanceof HTMLCollection)&&(t=Array.from(t));const e=(Array.isArray(t)?t:[t]).filter(n);return[...new Set(e)]}(t),c=function(t,e={}){const n=Object.assign(Object.assign({},s),e);return{selectors:(o=n.selectors,Array.isArray(o)?o.filter((t=>{return e=r,n=t,Object.values(e).includes(n);var e,n})):[]),whitelist:a(n.whitelist),blacklist:a(n.blacklist),root:d(n.root,t),combineWithinSelector:!!n.combineWithinSelector,combineBetweenSelectors:!!n.combineBetweenSelectors,includeTag:!!n.includeTag,maxCombinations:m(n.maxCombinations),maxCandidates:m(n.maxCandidates),useScope:!!n.useScope,maxResults:m(n.maxResults)};var o}(i[0],e),u=null!==(o=c.root)&&void 0!==o?o:S(i[0]);let l=0;for(const t of function*({elements:t,root:e,rootSelector:n="",options:o}){let r=e,i=n,c=!0;for(;c;){let n=!1;for(const c of z(t,r,i,o)){const{foundElements:o,selector:s}=c;if(n=!0,!h(t,s,e)){r=o[0],i=s;break}yield s}n||(c=!1)}}({elements:i,options:c,root:u,rootSelector:""}))if(yield t,l++,l>=c.maxResults)return;i.length>1&&(yield i.map((t=>X(t,c))).join(N),l++,l>=c.maxResults)||(yield Q(i,c.useScope?u:void 0))}const tt=X;return e})()));';var Xh=`(function() {
    if(window.onload) window.onload = new Proxy(window.onload, {
        apply: function(target, receiver, args) {
            if(!window._readium_blockEvents) {
                Reflect.apply(target, receiver, args);
                return;
            }
            _readium_blockedEvents.push([
                0, target, receiver, args
            ]);
        }
    });
})();
`;var un=class{constructor(e){if(this.detectedTools=new Set,!e.onDetected)throw new Error("onDetected callback is required");this.options=e,this.setupDetection()}isAutomationToolPresent(){let e=window;return e.domAutomation||e.domAutomationController?"Selenium":navigator.webdriver===!0?"Puppeteer/Playwright":e.__webdriver_evaluate||e.__selenium_evaluate?"Chrome Automation":e.callPhantom||e._phantom?"PhantomJS":e.__nightmare?"Nightmare":e.$testCafe?"TestCafe":null}setupDetection(){let e=this.isAutomationToolPresent();if(e){this.handleDetected(e);return}this.observer=new MutationObserver(()=>{let t=this.isAutomationToolPresent();t&&!this.detectedTools.has(t)&&this.handleDetected(t)}),this.observer.observe(document.documentElement,{childList:!0,subtree:!0,attributes:!0}),window.addEventListener("unload",()=>this.destroy())}handleDetected(e){this.detectedTools.add(e),this.options.onDetected?.(e)}destroy(){this.observer?.disconnect(),this.observer=void 0,this.detectedTools.clear()}};var rg=0;function ag(){return++rg}var sg=`
onmessage = function(event) {
  var action = event.data;
  var startTime = performance.now()

  console[action.type](...action.payload);
  postMessage({
    id: action.id,
    time: performance.now() - startTime
  })
}
`,qh=class{constructor(e,t){this.callbacks=new Map,this.worker=e,this.blobUrl=t,this.worker.onmessage=o=>{let n=o.data,r=n.id,a=this.callbacks.get(n.id);a&&(a({time:n.time}),this.callbacks.delete(r))},this.log=(...o)=>this.send("log",...o),this.table=(...o)=>this.send("table",...o),this.clear=(...o)=>this.send("clear",...o)}async send(e,...t){let o=ag();return new Promise((n,r)=>{this.callbacks.set(o,n),this.worker.postMessage({id:o,type:e,payload:t}),setTimeout(()=>{r(new Error("timeout")),this.callbacks.delete(o)},2e3)})}destroy(){this.worker.terminate(),URL.revokeObjectURL(this.blobUrl)}};qh.workerScript=sg;var ma=qh;function pa(i){return typeof window<"u"&&console?console[i]:(...e)=>{}}var $h=pa("log"),ga=pa("table"),Jh=pa("clear");async function fa(){if(typeof navigator<"u"&&navigator.brave&&navigator.brave.isBrave)try{return await Promise.race([navigator.brave.isBrave(),new Promise(i=>setTimeout(()=>i(!1),1e3))])}catch{return!0}return!1}function Zh(i){return i.excludes.some(e=>e())?!1:i.includes.some(e=>e())}var mn=class{constructor(e={}){if(this.isOpen=!1,this.checkCount=0,this.maxChecks=10,this.maxPrintTime=0,this.largeObjectArray=null,this.options={onDetected:e.onDetected||(()=>{}),onClosed:e.onClosed||(()=>{}),interval:e.interval||1e3,enableDebuggerDetection:e.enableDebuggerDetection||!1},!Ge.UA.Firefox)try{let t=new Blob([ma.workerScript],{type:"application/javascript"}),o=URL.createObjectURL(t),n=new Worker(o);this.workerConsole=new ma(n,o)}catch(t){console.warn("Failed to create Web Worker for DevTools detection:",t)}this.startDetection()}createLargeObjectArray(){let e={};for(let o=0;o<500;o++)e[`${o}`]=`${o}`;let t=[];for(let o=0;o<50;o++)t.push(e);return t}getLargeObjectArray(){return this.largeObjectArray===null&&(this.largeObjectArray=this.createLargeObjectArray()),this.largeObjectArray}async calcTablePrintTime(){let e=this.getLargeObjectArray();if(this.workerConsole)try{return(await this.workerConsole.table(e)).time}catch{let t=performance.now();return ga(e),performance.now()-t}else{let t=performance.now();return ga(e),performance.now()-t}}async calcLogPrintTime(){let e=this.getLargeObjectArray();if(this.workerConsole)return(await this.workerConsole.log(e)).time;{let t=performance.now();return $h(e),performance.now()-t}}isPerformanceDetectionEnabled(){return Zh({includes:[()=>!!Ge.UA.Chrome,()=>!!Ge.UA.Chromium,()=>!!Ge.UA.Safari,()=>!!Ge.UA.Firefox],excludes:[]})}isDebuggerDetectionEnabled(){return this.options.enableDebuggerDetection}async checkPerformanceBased(){if(!this.isPerformanceDetectionEnabled())return!1;let e=await this.calcTablePrintTime(),t=Math.max(await this.calcLogPrintTime(),await this.calcLogPrintTime());return this.maxPrintTime=Math.max(this.maxPrintTime,t),this.workerConsole?await this.workerConsole.clear():Jh(),e===0?!1:this.maxPrintTime===0?!!await fa():e>this.maxPrintTime*10}async checkDebuggerBased(){if(!this.isDebuggerDetectionEnabled()||await fa())return!1;let e=performance.now();try{(()=>{}).constructor("debugger")()}catch{debugger}return performance.now()-e>100}async detectDevTools(){return await this.checkPerformanceBased()?!0:this.options.enableDebuggerDetection&&this.checkCount>=this.maxChecks?await this.checkDebuggerBased():!1}startDetection(){this.intervalId=window.setInterval(async()=>{this.checkCount++;let e=await this.detectDevTools();e!==this.isOpen&&(this.isOpen=e,e?this.options.onDetected():this.options.onClosed()),this.checkCount>this.maxChecks*2&&(this.checkCount=0)},this.options.interval),window.addEventListener("beforeunload",()=>this.destroy())}isDevToolsOpen(){return this.isOpen}async checkNow(){let e=this.isOpen;return this.isOpen=await this.detectDevTools(),this.isOpen!==e&&(this.isOpen?this.options.onDetected():this.options.onClosed()),this.isOpen}destroy(){this.intervalId&&(clearInterval(this.intervalId),this.intervalId=void 0),this.workerConsole&&(this.workerConsole.destroy(),this.workerConsole=void 0),this.isOpen=!1,this.checkCount=0}};var pn=class{constructor(e){if(this.detected=!1,!e.onDetected)throw new Error("onDetected callback is required");this.options=e,this.setupDetection()}isIframed(){try{return window.self!==window.top?{isEmbedded:!0,isCrossOrigin:!window.top.location.href}:{isEmbedded:!1,isCrossOrigin:!1}}catch{return{isEmbedded:!0,isCrossOrigin:!0}}}setupDetection(){let{isEmbedded:e,isCrossOrigin:t}=this.isIframed();if(e){this.handleDetected(t);return}this.observer=new MutationObserver(()=>{let{isEmbedded:o,isCrossOrigin:n}=this.isIframed();o&&!this.detected&&(this.handleDetected(n),this.observer?.disconnect())}),this.observer.observe(document.documentElement,{childList:!0,subtree:!0,attributes:!0}),window.addEventListener("unload",()=>this.destroy())}handleDetected(e){this.detected=!0,this.options.onDetected?.(e)}destroy(){this.observer?.disconnect(),this.observer=void 0,this.detected=!1}};var gn=class{constructor(e={}){this.styleElement=null,this.beforePrintHandler=null,this.onPrintAttempt=e.onPrintAttempt,e.disable&&this.setupPrintProtection(e.watermark)}setupPrintProtection(e){let t=document.createElement("style");t.textContent=`
            @media print {
                body * {
                    display: none !important;
                }
                body::after {
                    content: "${e||"Printing has been disabled"}";
                    font-size: 200%;
                    display: block;
                    text-align: center;
                    margin-top: 50vh;
                    transform: translateY(-50%);
                }
            }
        `,document.head.appendChild(t),this.styleElement=t,this.beforePrintHandler=o=>(o.preventDefault(),this.onPrintAttempt?.(),!1),window.addEventListener("beforeprint",this.beforePrintHandler)}destroy(){this.beforePrintHandler&&(window.removeEventListener("beforeprint",this.beforePrintHandler),this.beforePrintHandler=null),this.styleElement?.parentNode&&(this.styleElement.parentNode.removeChild(this.styleElement),this.styleElement=null)}};var fn=class{constructor(e={}){this.onContextMenuBlocked=e.onContextMenuBlocked,this.contextMenuHandler=this.handleContextMenu.bind(this),document.addEventListener("contextmenu",this.contextMenuHandler,!0),window.addEventListener("unload",()=>this.destroy())}handleContextMenu(e){e.preventDefault(),e.stopPropagation();let t={type:"context_menu",timestamp:Date.now(),clientX:e.clientX,clientY:e.clientY,targetFrameSrc:""};return this.onContextMenuBlocked&&this.onContextMenuBlocked(t),!1}destroy(){this.contextMenuHandler&&(document.removeEventListener("contextmenu",this.contextMenuHandler,!0),this.contextMenuHandler=void 0)}};var Sn="readium:navigator:suspiciousActivity",yn=class{dispatchSuspiciousActivity(e,t){let o=new CustomEvent(Sn,{detail:{type:e,timestamp:Date.now(),...t}});window.dispatchEvent(o)}constructor(e={}){e.monitorDevTools&&(this.devToolsDetector=new mn({onDetected:()=>{this.dispatchSuspiciousActivity("developer_tools",{targetFrameSrc:"",key:"",code:"",keyCode:-1,ctrlKey:!1,altKey:!1,shiftKey:!1,metaKey:!1})}})),e.checkAutomation&&(this.automationDetector=new un({onDetected:t=>{this.dispatchSuspiciousActivity("automation_detected",{tool:t})}})),e.checkIFrameEmbedding&&(this.iframeEmbeddingDetector=new pn({onDetected:t=>{this.dispatchSuspiciousActivity("iframe_embedding_detected",{isCrossOrigin:t})}})),e.protectPrinting?.disable&&(this.printProtector=new gn({...e.protectPrinting,onPrintAttempt:()=>{this.dispatchSuspiciousActivity("print",{})}})),e.disableContextMenu&&(this.contextMenuProtector=new fn({onContextMenuBlocked:t=>{this.dispatchSuspiciousActivity("context_menu",t)}}))}destroy(){this.automationDetector?.destroy(),this.devToolsDetector?.destroy(),this.iframeEmbeddingDetector?.destroy(),this.printProtector?.destroy(),this.contextMenuProtector?.destroy()}};var _n="readium:navigator:keyboardPeripheral",bn=class{constructor(e={}){this.keyManager=new Bt,this.setupKeyboardPeripherals(e.keyboardPeripherals||[])}setupKeyboardPeripherals(e){if(e.length>0){let t=o=>{let n=new CustomEvent(_n,{detail:o});window.dispatchEvent(n)};this.keydownHandler=this.keyManager.createUnifiedHandler("",e,t),this.keydownHandler&&document.addEventListener("keydown",this.keydownHandler,!0)}window.addEventListener("unload",()=>this.destroy())}destroy(){this.keydownHandler&&(document.removeEventListener("keydown",this.keydownHandler,!0),this.keydownHandler=void 0)}};var lg=i=>{let e=i.join(" ");return["upgrade-insecure-requests",`default-src ${e} blob:`,"connect-src 'none'",`script-src ${e} blob: 'unsafe-inline'`,`style-src ${e} blob: 'unsafe-inline'`,`img-src ${e} blob: data:`,`font-src ${e} blob: data:`,`object-src ${e} blob:`,`child-src ${e}`,"form-action 'none'"].join("; ")},Ri=class{constructor(e,t,o,n){this.injector=null,this.pub=e,this.item=o,this.burl=o.toURL(t)||"",this.cssProperties=n.cssProperties,this.injector=n.injector??null}async build(e=!1){if(this.item.mediaType.isHTML)return await this.buildHtmlFrame(e);if(this.item.mediaType.isBitmap||this.item.mediaType.equals(Pe.SVG))return this.buildImageFrame();throw Error("Unsupported frame mediatype "+this.item.mediaType.string)}async buildHtmlFrame(e=!1){let t=await this.pub.get(this.item).readAsString();if(!t)throw new Error(`Failed reading item ${this.item.href}`);let o=new DOMParser().parseFromString(t,this.item.mediaType.string),n=o.querySelector("parsererror");if(n){let r=n.querySelector("div");throw new Error(`Failed parsing item ${this.item.href}: ${r?.textContent||n.textContent}`)}return this.injector&&await this.injector.injectForDocument(o,this.item),this.finalizeDOM(o,this.pub.baseURL,this.burl,this.item.mediaType,e,this.cssProperties)}buildImageFrame(){let e=document.implementation.createHTMLDocument(this.item.title||this.item.href),t=document.createElement("img");return t.src=this.burl||"",t.alt=this.item.title||"",t.decoding="async",e.body.appendChild(t),this.finalizeDOM(e,this.pub.baseURL,this.burl,this.item.mediaType,!0)}setProperties(e,t){for(let o in e){let n=e[o];n&&t.documentElement.style.setProperty(o,n)}}finalizeDOM(e,t,o,n,r=!1,a){if(!e)return"";let s=this.injector?.getAllowedDomains?.()||[],c=[...new Set([...t?[t]:[],...s])].filter(Boolean);if(a&&!r&&this.setProperties(a,e),e.body.querySelectorAll("img").forEach(h=>{h.setAttribute("fetchpriority","high")}),n.isHTML&&this.pub.metadata.languages?.[0]){let h=this.pub.metadata.languages[0];if(n===Pe.XHTML){let d=e.documentElement.lang||e.documentElement.getAttribute("xml:lang"),u=e.body.lang||e.body.getAttribute("xml:lang");u&&!d?(e.documentElement.lang=u,e.documentElement.setAttribute("xml:lang",u),e.body.removeAttribute("xml:lang"),e.body.removeAttribute("lang")):d||(e.documentElement.lang=h,e.documentElement.setAttribute("xml:lang",h))}else n===Pe.HTML&&!e.documentElement.lang&&(e.documentElement.lang=h)}if(Rt(this.pub.metadata)==="rtl"&&!e.documentElement.dir&&!e.body.dir&&(e.documentElement.dir=O.rtl),o!==void 0){let h=e.createElement("base");h.href=o,h.dataset.readium="true",e.head.firstChild.before(h)}let l=e.createElement("meta");return l.httpEquiv="Content-Security-Policy",l.content=lg(c),l.dataset.readium="true",e.head.firstChild.before(l),URL.createObjectURL(new Blob([new XMLSerializer().serializeToString(e)],{type:n.isHTML?n.string:"application/xhtml+xml"}))}};var Jt=class{constructor(e,t={},o=[],n=[]){this.timelineFragmentIds=n,this.hidden=!0,this.destroyed=!1,this.currModules=[],this.frame=document.createElement("iframe"),this.frame.sandbox.value="allow-same-origin allow-scripts",this.frame.classList.add("readium-navigator-iframe"),this.frame.style.visibility="hidden",this.frame.style.setProperty("aria-hidden","true"),this.frame.style.opacity="0",this.frame.style.position="absolute",this.frame.style.pointerEvents="none",this.frame.style.transition="visibility 0s, opacity 0.1s linear",this.source=e,this.contentProtectionConfig={...t},this.keyboardPeripheralsConfig=[...o]}async load(e){return new Promise((t,o)=>{if(this.loader){let n=this.frame.contentWindow;if([...this.currModules].sort().join("|")===[...e].sort().join("|")){try{t(n)}catch{}return}this.comms?.halt(),this.loader.destroy(),this.loader=new ht(n,e),this.currModules=e,this.comms=void 0;try{t(n)}catch{}return}this.frame.onload=()=>{let n=this.frame.contentWindow;this.loader=new ht(n,e),this.currModules=e;try{t(n)}catch{}},this.frame.onerror=n=>{try{o(n)}catch{}},this.frame.contentWindow.location.replace(this.source)})}applyContentProtection(){this.comms||this.comms.resume(),this.comms.send("peripherals_protection",this.contentProtectionConfig),this.keyboardPeripheralsConfig&&this.keyboardPeripheralsConfig.length>0&&(this.conditionBridge?.destroy(),this.conditionBridge=new Ci(this.keyboardPeripheralsConfig,e=>{e.length>0&&this.comms.send("keyboard_peripherals",e)}),this.conditionBridge.setup()),this.contentProtectionConfig.monitorScrollingExperimental&&this.comms.send("scroll_protection",{}),this.contentProtectionConfig.protectPrinting?.disable&&this.comms.send("print_protection",this.contentProtectionConfig.protectPrinting)}async destroy(){this.conditionBridge?.destroy(),await this.hide(),this.loader?.destroy(),this.frame.remove(),this.destroyed=!0}async hide(){if(!this.destroyed){if(this.frame.style.visibility="hidden",this.frame.style.setProperty("aria-hidden","true"),this.frame.style.opacity="0",this.frame.style.pointerEvents="none",this.hidden=!0,this.frame.blur(),this.frame.parentElement)return this.comms===void 0||!this.comms.ready?void 0:new Promise((e,t)=>{this.comms?.send("unfocus",void 0,o=>{this.comms?.halt(),e()})});this.comms?.halt()}}async show(e){if(this.destroyed)throw Error("Trying to show frame when it doesn't exist");if(!this.frame.parentElement)throw Error("Trying to show frame that is not attached to the DOM");return this.comms?this.comms.resume():this.comms=new Vt(this.frame.contentWindow,this.source),new Promise((t,o)=>{this.comms?.send("activate",void 0,()=>{this.comms?.send("focus",void 0,()=>{this.applyContentProtection(),this.timelineFragmentIds.length>0&&this.comms?.send("timeline_entries",this.timelineFragmentIds);let n=()=>{this.frame.style.removeProperty("visibility"),this.frame.style.removeProperty("aria-hidden"),this.frame.style.removeProperty("opacity"),this.frame.style.removeProperty("pointer-events"),this.hidden=!1,Ge.UA.WebKit&&this.comms?.send("force_webkit_recalc",void 0),t()};e!==void 0?this.comms?.send("go_progression",e,n):n()})})})}setCSSProperties(e){this.destroyed||!this.frame.contentWindow||(this.hidden&&(this.comms?this.comms?.resume():this.comms=new Vt(this.frame.contentWindow,this.source)),this.comms?.send("update_properties",e),this.hidden&&this.comms?.halt())}get iframe(){if(this.destroyed)throw Error("Trying to use frame when it doesn't exist");return this.frame}get realSize(){if(this.destroyed)throw Error("Trying to use frame client rect when it doesn't exist");return this.frame.getBoundingClientRect()}get isDestroyed(){return this.destroyed}get window(){if(this.destroyed||!this.frame.contentWindow)throw Error("Trying to use frame window when it doesn't exist");return this.frame.contentWindow}get atLeft(){return this.window.scrollX<5}get atRight(){return this.window.scrollX>this.window.document.scrollingElement.scrollWidth-this.window.innerWidth-5}get msg(){return this.comms}get ldr(){return this.loader}};(function(e){let t=e.prototype.hide,o=e.prototype.setCSSProperties,n=e.prototype.load,r=e.prototype.show,a=c=>(c.visibilityQueue||(c.visibilityQueue={tail:null,last:null}),c.visibilityQueue),s=(c,l,h)=>{let d=a(c);if(l==="hide"&&d.last?.kind==="hide")return d.last.promise;let u;if(d.tail)u=d.tail.then(h);else try{u=Promise.resolve(h())}catch(g){u=Promise.reject(g)}let m={kind:l,promise:u};d.last=m;let p=u.then(()=>{},()=>{});return d.tail=p,p.then(()=>{d.tail===p&&(d.tail=null),d.last===m&&(d.last=null)}),u};e.prototype.hide=function(){return s(this,"hide",()=>t.call(this))},e.prototype.show=function(...c){return s(this,"show",()=>r.apply(this,c))},e.prototype.setCSSProperties=function(...c){s(this,"style",()=>o.apply(this,c)).catch(()=>{})},e.prototype.load=function(...c){return s(this,"load",()=>n.apply(this,c))}})(Jt);var cg=5,hg=3,vn=class{constructor(e,t,o,n,r,a,s){this.pool=new Map,this.blobs=new Map,this.inprogress=new Map,this.pendingUpdates=new Map,this.injector=null,this.container=e,this.positions=t,this.currentCssProperties=o,this.injector=n??null,this.contentProtectionConfig=r||{},this.keyboardPeripheralsConfig=a||[],this.getFragmentIds=s??(()=>[])}async destroy(){this.closed=!0;let e=this.inprogress.values(),t=e.next(),o=[];for(;t.value;)o.push(t.value),t=e.next();o.length>0&&await Promise.allSettled(o),this.inprogress.clear();let n=this.pool.values(),r=n.next();for(;r.value;)await r.value.destroy(),r=n.next();this.pool.clear(),this.blobs.forEach(a=>{this.injector?.releaseBlobUrl?.(a),URL.revokeObjectURL(a)}),this.injector?.dispose(),this.container.childNodes.forEach(a=>{(a.nodeType===Node.ELEMENT_NODE||a.nodeType===Node.TEXT_NODE)&&a.remove()})}async update(e,t,o,n=!1){let r=Ri,a=Jt,s=cg,c=hg,l=this.positions.findIndex(p=>p.locations.position===t.locations.position);if(l<0)throw Error(`Locator not found in position list: ${t.locations.position}`);let h=this.positions[l].href;this.inprogress.has(h)&&await this.inprogress.get(h).catch(()=>{}),this.building??=new Map,this.generation??=0;let d=p=>{this.injector?.releaseBlobUrl?.(p),URL.revokeObjectURL(p)},u=this.ticket={},m=(async()=>{let p=new Set,g=new Set;this.positions.forEach((k,$)=>{($>l+s||$<l-s)&&p.add(k.href),$<l+c&&$>l-c&&g.add(k.href)});let f=e.readingOrder.findIndexWithHref(h),y=new Set(g);for(let k of[e.readingOrder.items[f+1],f>0?e.readingOrder.items[f-1]:null])k?.href&&y.add(k.href);(n||this.currentBaseURL!==void 0&&e.baseURL!==this.currentBaseURL)&&(this.blobs.forEach(d),this.blobs.clear(),n&&this.pendingUpdates.clear(),this.generation++),this.currentBaseURL=e.baseURL;let w=(k,$)=>this.closed||k!==this.generation||$!==h&&!this.keep.has($),x=async k=>{if(this.pendingUpdates.get(k)?.inPool===!1){let et=this.blobs.get(k);et&&(d(et),this.blobs.delete(k),this.pendingUpdates.delete(k))}if(this.pool.has(k)){let et=this.pool.get(k);if(this.blobs.has(k)){await et.load(o);return}this.pool.delete(k),this.pendingUpdates.delete(k),await et.destroy()}let $=e.readingOrder.findWithHref(k);if(!$)return;let Xi=this.generation;if(!this.blobs.has(k)){let et=await new r(e,this.currentBaseURL||"",$,{cssProperties:this.currentCssProperties,injector:this.injector}).build();if(this.closed||Xi!==this.generation){d(et);return}this.blobs.set(k,et)}if(w(Xi,k))return;let Nt=new a(this.blobs.get(k),this.contentProtectionConfig,this.keyboardPeripheralsConfig,this.getFragmentIds(k));if(k!==h&&await Nt.hide(),this.container.appendChild(Nt.iframe),await Nt.load(o),w(Xi,k)){await Nt.destroy();return}this.pool.set(k,Nt)},C=async k=>{for(;this.building.has(k);)await this.building.get(k).catch(()=>{});if(this.closed)return;let $=x(k);this.building.set(k,$);try{await $}finally{this.building.get(k)===$&&this.building.delete(k)}};if(await C(h),this.ticket===u&&!this.closed){this.keep=y;for(let k of p){if(y.has(k)||!this.pool.has(k))continue;let $=this.pool.get(k);this.pool.delete(k),this.pendingUpdates.has(k)&&this.pendingUpdates.set(k,{inPool:!1}),$.destroy().catch(()=>{})}}let T=this.pool.get(h);if(this.ticket===u&&!this.closed&&(T?.source!==this._currentFrame?.source||n)){await this._currentFrame?.hide(),T&&(await T.load(o),await T.show(t.locations.progression)),this._currentFrame=T;let k=T&&this.container.ownerDocument.activeElement;k&&k.tagName==="IFRAME"&&k!==T.iframe&&T.iframe.focus({preventScroll:!0})}let Y=k=>e.readingOrder.findIndexWithHref(k),W=[...y].filter(k=>k!==h),V=W.filter(k=>Y(k)>f).sort((k,$)=>Y(k)-Y($)),ci=W.filter(k=>Y(k)<=f).sort((k,$)=>Y($)-Y(k));(async()=>{for(let k of[...V,...ci])if(!(this.closed||!this.keep.has(k)))try{await C(k)}catch{}})()})();this.inprogress.set(h,m);try{await m}finally{this.inprogress.get(h)===m&&this.inprogress.delete(h)}}setCSSProperties(e){if(!((t,o)=>{let n=Object.keys(t),r=Object.keys(o);if(n.length!==r.length)return!1;for(let a of n)if(t[a]!==o[a])return!1;return!0})(this.currentCssProperties||{},e)){this.currentCssProperties=e,this.pool.forEach(t=>{t.setCSSProperties(e)});for(let t of this.blobs.keys())this.pendingUpdates.set(t,{inPool:this.pool.has(t)})}}get currentFrames(){return[this._currentFrame]}get currentBounds(){let e={x:0,y:0,width:0,height:0,top:0,right:0,bottom:0,left:0,toJSON(){return this}};return this.currentFrames.forEach(t=>{if(!t)return;let o=t.realSize;e.x=Math.min(e.x,o.x),e.y=Math.min(e.y,o.y),e.width+=o.width,e.height=Math.max(e.height,o.height),e.top=Math.min(e.top,o.top),e.right=Math.min(e.right,o.right),e.bottom=Math.min(e.bottom,o.bottom),e.left=Math.min(e.left,o.left)}),e}evict(e){if(this.pool.has(e)||this.building?.has(e))return;let t=this.blobs.get(e);t&&(this.injector?.releaseBlobUrl?.(t),URL.revokeObjectURL(t),this.blobs.delete(e),this.pendingUpdates?.delete(e))}};var wn=class{constructor(e,t,o,n={},r=[]){this.currModules=[],this.cachedPage=void 0,this.peripherals=e,this.debugHref=o,this.contentProtectionConfig={...n},this.keyboardPeripheralsConfig=[...r],this.frame=document.createElement("iframe"),this.frame.sandbox.value="allow-same-origin allow-scripts",this.frame.classList.add("readium-navigator-iframe"),this.frame.classList.add("blank"),this.frame.scrolling="no",this.frame.style.visibility="hidden",this.frame.style.setProperty("aria-hidden","true"),this.frame.style.display="none",this.frame.style.position="absolute",this.frame.style.pointerEvents="none",this.frame.style.transformOrigin="0 0",this.frame.style.transform="scale(1)",this.frame.style.background="#fff",this.frame.style.touchAction="none",this.frame.dataset.originalHref=o,this.source="about:blank",this.wrapper=document.createElement("div"),this.wrapper.style.position="relative",this.wrapper.style.float=this.wrapper.style.cssFloat=t===O.rtl?"right":"left",this.wrapper.appendChild(this.frame)}async load(e,t){return this.source===t&&this.loadPromise&&[...this.currModules].sort().join("|")===[...e].sort().join("|")?this.loadPromise:(this.loaded&&this.source!==t&&this.window.stop(),this.source=t,this.loadPromise=new Promise((o,n)=>{if(this.loader&&this.loaded){let r=this.frame.contentWindow;if([...this.currModules].sort().join("|")===[...e].sort().join("|")){try{o(r),this.loadPromise=void 0}catch{}return}this.comms?.halt(),this.loader.destroy(),this.loader=new ht(r,e),this.currModules=e,this.comms=void 0;try{o(r),this.loadPromise=void 0}catch{}return}this.frame.addEventListener("load",()=>{let r=this.frame.contentWindow;this.loader=new ht(r,e),this.currModules=e,this.peripherals.observe(this.wrapper),this.peripherals.observe(r);try{o(r)}catch{}},{once:!0}),this.frame.addEventListener("error",r=>{try{n(r.error),this.loadPromise=void 0}catch{}},{once:!0}),this.frame.style.removeProperty("display"),this.frame.contentWindow.location.replace(this.source)}),this.loadPromise)}loadPageSize(){let e=this.frame.contentWindow,t=e.document.head.querySelector("meta[name=viewport]");if(t){let o=/(\w+) *= *([^\s,]+)/g,n,r=0,a=0;for(;n=o.exec(t.content);)n[1]==="width"?r=Number.parseFloat(n[2]):n[1]==="height"&&(a=Number.parseFloat(n[2]));if(r>0&&a>0)return{width:r,height:a}}return{width:e.document.body.scrollWidth,height:e.document.body.scrollHeight}}update(e){if(!this.loaded)return;let t=this.loadPageSize();this.frame.style.height=`${t.height}px`,this.frame.style.width=`${t.width}px`;let o=Math.min(this.wrapper.clientWidth/t.width,this.wrapper.clientHeight/t.height);this.frame.style.transform=`scale(${o})`;let n=this.frame.getBoundingClientRect(),r=this.wrapper.clientHeight-n.height;if(this.frame.style.top=`${r/2}px`,e===we.left){let a=this.wrapper.clientWidth-n.width;this.frame.style.left=`${a}px`}else if(e===we.center){let a=this.wrapper.clientWidth-n.width;this.frame.style.left=`${a/2}px`}else this.frame.style.left="0px";this.frame.style.removeProperty("visibility"),this.frame.style.removeProperty("aria-hidden"),this.frame.style.removeProperty("pointer-events"),this.frame.classList.remove("blank"),this.frame.classList.add("loaded")}async destroy(){this.conditionBridge?.destroy(),await this.unfocus(),this.loader?.destroy(),this.wrapper.remove()}async unload(){if(this.loaded)return this.deselect(),this.frame.style.visibility="hidden",this.frame.style.setProperty("aria-hidden","true"),this.frame.style.pointerEvents="none",this.frame.classList.add("blank"),this.frame.classList.remove("loaded"),this.comms?.halt(),this.loader?.destroy(),this.comms=void 0,this.frame.blur(),new Promise((e,t)=>{this.frame.addEventListener("load",()=>{try{this.showPromise=void 0,e()}catch{}},{once:!0}),this.frame.addEventListener("error",o=>{try{this.showPromise=void 0,t(o.error)}catch{}},{once:!0}),this.source="about:blank",this.frame.contentWindow.location.replace("about:blank"),this.frame.style.display="none"})}deselect(){this.frame.contentWindow?.getSelection()?.removeAllRanges()}async unfocus(){if(this.frame.parentElement)return this.comms===void 0?void 0:(this.frame.blur(),new Promise((e,t)=>{this.comms?.send("unfocus",void 0,o=>{this.comms?.halt(),this.showPromise=void 0,e()})}));this.comms?.halt()}applyContentProtection(){this.comms||this.comms.resume(),this.comms.send("peripherals_protection",this.contentProtectionConfig),this.keyboardPeripheralsConfig&&this.keyboardPeripheralsConfig.length>0&&(this.conditionBridge?.destroy(),this.conditionBridge=new Ci(this.keyboardPeripheralsConfig,e=>{e.length>0&&this.comms.send("keyboard_peripherals",e)}),this.conditionBridge.setup()),this.contentProtectionConfig.protectPrinting?.disable&&this.comms.send("print_protection",this.contentProtectionConfig.protectPrinting)}async show(e){if(!this.frame.parentElement){console.warn("Trying to show frame that is not attached to the DOM");return}if(!this.loaded){this.showPromise=void 0;return}return this.showPromise?(this.cachedPage!==e&&(this.update(e),this.cachedPage=e),this.showPromise):(this.cachedPage=e,this.comms?this.comms.resume():this.comms=new Vt(this.frame.contentWindow,this.source),this.showPromise=new Promise((t,o)=>{this.comms.send("focus",void 0,n=>{this.update(this.cachedPage),this.applyContentProtection(),t()})}),this.showPromise)}async activate(){return new Promise((e,t)=>{if(!this.comms)return e();this.comms?.send("activate",void 0,()=>{e()})})}get element(){return this.wrapper}get iframe(){return this.frame}get realSize(){return this.frame.getBoundingClientRect()}get loaded(){return this.frame.contentWindow&&this.frame.contentWindow.location.href!=="about:blank"}set width(e){let t=`${e}%`;this.wrapper.style.width!==t&&(this.wrapper.style.width=t)}set height(e){let t=`${e}px`;this.wrapper.style.height!==t&&(this.wrapper.style.height=t)}get window(){if(!this.frame.contentWindow)throw Error("Trying to use frame window when it doesn't exist");return this.frame.contentWindow}get atLeft(){return this.window.scrollX<5}get atRight(){return this.window.scrollX>this.window.document.scrollingElement.scrollWidth-this.window.innerWidth-5}get msg(){return this.comms}get ldr(){return this.loader}};var dg=(i=>(i[i.Left=0]="Left",i[i.Center=1]="Center",i[i.Right=2]="Right",i))(dg||{}),ug=(i=>(i[i.Top=0]="Top",i[i.Middle=1]="Middle",i[i.Bottom=2]="Bottom",i))(ug||{}),xn=class{constructor(){this.outerWidth=0,this.outerHeight=0,this.HTML=document.documentElement,this.Head=document.head,this.Body=document.body}refreshOuterPixels(e){Ge.OS.iOS||(this.outerHeight=window.outerHeight-window.innerHeight,Ge.OS.Android&&Ge.UA.Chrome&&window.screen.height>window.innerHeight&&(this.outerHeight=(window.screen.height-window.innerHeight)/1.5),this.outerWidth=window.outerWidth-window.innerWidth)}getBibiEventCoord(e,t=0){let o={X:0,Y:0};return/^touch/.test(e.type)?(o.X=e.touches[t].screenX,o.Y=e.touches[t].screenY):(o.X=e.screenX,o.Y=e.screenY),(e.target.ownerDocument?.documentElement||e.target.documentElement)===this.HTML&&(o.X-=this.HTML.scrollLeft+this.Body.scrollLeft,o.Y-=this.HTML.scrollTop+this.Body.scrollTop),o.X-=this.outerWidth,o.Y-=this.outerHeight,o}getTouchDistance(e){if(e.touches.length!==2)return 0;let t=e.touches[0].screenX-this.outerWidth,o=e.touches[0].screenY-this.outerHeight,n=e.touches[1].screenX-this.outerWidth,r=e.touches[1].screenY-this.outerHeight;return Math.sqrt(Math.pow(n-t,2)+Math.pow(r-o,2))}getTouchCenter(e){if(e.touches.length!==2)return null;let t=this.HTML.scrollLeft+this.Body.scrollLeft,o=this.HTML.scrollTop+this.Body.scrollTop,n=e.touches[0].screenX-this.outerWidth-t,r=e.touches[0].screenY-this.outerHeight-o,a=e.touches[1].screenX-this.outerWidth-t,s=e.touches[1].screenY-this.outerHeight-o;return{X:(n+a)/2,Y:(r+s)/2}}getBibiEvent(e){if(!e)return{Coord:null,Division:null,Ratio:null,Target:null};let t=this.getBibiEventCoord(e),o=.3,n={X:t.X/window.innerWidth,Y:t.Y/window.innerHeight},r,a,s,c;s=r=o,c=a=1-o;let l={X:null,Y:null};return n.X<s?l.X=0:c<n.X?l.X=2:l.X=1,n.Y<r?l.Y=0:a<n.Y?l.Y=2:l.Y=1,{Target:e.target,Coord:t,Ratio:n,Division:l}}};var kn=class{constructor(){this._DOM={show:!1,pinchTarget:document.createElement("div"),touch1:document.createElement("div"),touch2:document.createElement("div"),center:document.createElement("div"),stats:document.createElement("div")},this._DOM.show=!0,this._DOM.pinchTarget.style.zIndex=this._DOM.stats.style.zIndex=this._DOM.center.style.zIndex=this._DOM.touch1.style.zIndex=this._DOM.touch2.style.zIndex="100000",this._DOM.pinchTarget.style.position=this._DOM.stats.style.position=this._DOM.center.style.position=this._DOM.touch1.style.position=this._DOM.touch2.style.position="absolute",this._DOM.pinchTarget.style.borderRadius=this._DOM.center.style.borderRadius=this._DOM.touch1.style.borderRadius=this._DOM.touch2.style.borderRadius="50%",this._DOM.pinchTarget.style.pointerEvents=this._DOM.stats.style.pointerEvents=this._DOM.center.style.pointerEvents=this._DOM.touch1.style.pointerEvents=this._DOM.touch2.style.pointerEvents="none",this._DOM.pinchTarget.style.display=this._DOM.center.style.display=this._DOM.touch1.style.display=this._DOM.touch2.style.display="none",this._DOM.pinchTarget.style.paddingTop=this._DOM.center.style.paddingTop="10px",this._DOM.pinchTarget.style.width=this._DOM.pinchTarget.style.height=this._DOM.center.style.width=this._DOM.center.style.height="10px",this._DOM.pinchTarget.style.backgroundColor="green",this._DOM.center.style.backgroundColor="red",this._DOM.touch1.style.backgroundColor=this._DOM.touch2.style.backgroundColor="blue",this._DOM.touch1.style.height=this._DOM.touch2.style.height="20px",this._DOM.touch1.style.width=this._DOM.touch2.style.width="20px",this._DOM.touch1.style.paddingTop=this._DOM.touch2.style.paddingTop="20px",this._DOM.touch1.textContent="1",this._DOM.touch2.textContent="2",this._DOM.stats.style.padding="20px",this._DOM.stats.style.backgroundColor="rgba(0,0,0,0.5)",this._DOM.stats.style.color="white",this._DOM.stats.textContent="[stats]",document.body.appendChild(this._DOM.stats),document.body.appendChild(this._DOM.center),document.body.appendChild(this._DOM.touch1),document.body.appendChild(this._DOM.touch2),document.body.appendChild(this._DOM.pinchTarget)}get show(){return this.DOM.show}get DOM(){return this._DOM}};var Qh=6,ya=1.02,ed=50,Cn=class{constructor(e,t=!1){this.dragState=0,this.minimumMoved=!1,this.pan={startX:0,endX:0,startY:0,overscrollX:0,overscrollY:0,letItGo:!1,preventClick:!1,translateX:0,translateY:0,touchID:0},this.pinch={startDistance:0,startScale:0,target:{X:0,Y:0},touchN:0,startTranslate:{X:0,Y:0}},this._scale=1,this.scaleDebouncer=0,this.frameBounds=null,this.debugger=null,this.btouchstartHandler=this.touchstartHandler.bind(this),this.btouchendHandler=this.touchendHandler.bind(this),this.btouchmoveHandler=this.touchmoveHandler.bind(this),this.bdblclickHandler=this.dblclickHandler.bind(this),this.bmousedownHandler=this.mousedownHandler.bind(this),this.bmouseupHandler=this.mouseupHandler.bind(this),this.bmousemoveHandler=this.mousemoveHandler.bind(this),this.moveFrame=0,this.manager=e,this.coordinator=new xn,this.attachEvents(),t&&(this.debugger=new kn)}get scale(){return this._scale}set scale(e){isNaN(e)&&(e=1),window.clearTimeout(this.scaleDebouncer),this.scaleDebouncer=window.setTimeout(()=>{this.dragState===0&&this.scale<ya&&(this.pan.translateX=0,this.pan.translateY=0,this.clearPan(),this.manager.updateBookStyle()),this.manager.listener("zoom",e)},100),this._scale=e}attachEvents(){this.observe(this.manager.spineElement),this.pan={startX:0,startY:0,endX:0,overscrollX:0,overscrollY:0,letItGo:!1,preventClick:!1,translateX:0,translateY:0,touchID:0},this.pinch={startDistance:0,startScale:0,target:{X:0,Y:0},startTranslate:{X:0,Y:0},touchN:0}}clearPan(){this.pan.letItGo=!1,this.pan.touchID=0,this.pan.endX=0,this.pan.overscrollX=0,this.pan.overscrollY=0}clearPinch(){this.pinch={startDistance:0,startScale:this.pinch.startScale,target:{X:0,Y:0},touchN:0,startTranslate:{X:0,Y:0}}}observe(e){e.addEventListener("touchstart",this.btouchstartHandler),e.addEventListener("touchend",this.btouchendHandler),e.addEventListener("touchmove",this.btouchmoveHandler,{passive:!0}),e.addEventListener("dblclick",this.bdblclickHandler,{passive:!0}),e.addEventListener("mousedown",this.bmousedownHandler),e.addEventListener("mouseup",this.bmouseupHandler),e.addEventListener("mousemove",this.bmousemoveHandler)}clickHandler(e){}touchstartHandler(e){if(["TEXTAREA","OPTION","INPUT","SELECT"].indexOf(e.target.nodeName)!==-1)return;switch(e.stopPropagation(),this.frameBounds=this.manager.currentBounds,this.coordinator.refreshOuterPixels(this.frameBounds),e.touches.length){case 3:return;case 2:{e.preventDefault(),this.pinch.startDistance=this.coordinator.getTouchDistance(e);let o=this.startTouch(e);this.pan.startX=o.X,this.pan.startY=o.Y,this.dragState=2,this.manager.updateBookStyle(!0),this.isScaled?(this.pinch.target.X-=this.pan.translateX*(this.pinch.startScale/this.scale),this.pinch.target.Y-=this.pan.translateY*(this.pinch.startScale/this.scale),this.pinch.target={X:0,Y:0},this.pinch.startScale=1/this.scale):(this.pinch.target={X:0,Y:0},this.pinch.startScale=this.scale),this.pinch.startTranslate={X:this.pan.translateX,Y:this.pan.translateY},this.debugger?.show&&(this.debugger.DOM.touch2.style.display="",this.debugger.DOM.center.style.display="",this.debugger.DOM.pinchTarget.style.display="");return}case 1:this.pan.touchID=e.touches[0].identifier,this.debugger?.show&&(this.debugger.DOM.touch1.style.display="");default:this.dragState<1&&(this.dragState=1),this.manager.updateBookStyle(!0)}this.manager.updateSpineStyle(!1);let t=this.startTouch(e);this.pan.startX=t.X,this.pan.startY=t.Y}startTouch(e){let t=this.coordinator.getTouchCenter(e)||this.coordinator.getBibiEventCoord(e);return{X:t.X-this.manager.width/2-this.pan.translateX*this.scale+this.manager.width/2,Y:t.Y-this.manager.height/2-this.pan.translateY*this.scale+this.manager.height/2}}touchendHandler(e){if(e.stopPropagation(),!e.touches||e.touches.length===0)this.pan.endX&&!this.isScaled?(this.pinch.touchN&&(this.pan.endX=this.pan.startX),this.updateAfterDrag()):!this.pinch.touchN&&Math.abs(this.pan.overscrollX)>ed&&Math.abs(this.pan.overscrollY)<ed/2&&(this.pan.startX=0,this.pan.endX=-this.pan.overscrollX,this.updateAfterDrag()),this.dragState=0,this.minimumMoved=!1,this.clearPinch(),this.debugger?.show&&(this.debugger.DOM.center.style.display="none",this.debugger.DOM.touch1.style.display="none",this.debugger.DOM.touch2.style.display="none");else if(e.touches.length===1){this.dragState=1,e.touches[0].identifier!==this.pan.touchID&&(this.pan.touchID=e.touches[0].identifier),this.debugger?.show&&(this.debugger.DOM.center.style.display="none",this.debugger.DOM.touch2.style.display="none",this.debugger.DOM.pinchTarget.style.display="none");let t=this.startTouch(e);this.pan.startX=t.X,this.pan.startY=t.Y}window.setTimeout(()=>{this.manager.updateBookStyle(!0),this.dragState===0&&(this.scale<ya&&(this.pan.translateX=0,this.pan.translateY=0),this.clearPan()),this.manager.updateBookStyle(!0)},50)}touchmoveHandler(e){e.stopPropagation();let t=this.coordinator.getBibiEventCoord(e);Math.abs(this.pan.startY-t.Y)+Math.abs(this.pan.startX-t.X)>5&&(this.minimumMoved||(this.manager.deselect(),this.minimumMoved=!0),this.dragState<1&&(this.dragState=1));let o=this.coordinator?.getTouchDistance(e),n=!1,r=this.scale;if(this.dragState===2&&o){if(this.pinch.touchN++,this.pinch.touchN<4)return;let a=o/this.pinch.startDistance*this.scale;a>=Qh&&(a=Qh),a<=ya&&(a=1),this.scale=a,this.pinch.startDistance=o,n=!0}if(this.pan.letItGo===!1&&(this.pan.letItGo=Math.abs(this.pan.startY-t.Y)<Math.abs(this.pan.startX-t.X)),this.debugger?.show&&(this.debugger.DOM.touch1.style.top=`${t.Y-10}px`,this.debugger.DOM.touch1.style.left=`${t.X-10}px`,this.debugger.DOM.touch1.innerText=`${t.X.toFixed(2)},${t.Y.toFixed(2)}`),this.dragState>0&&this.isScaled||this.dragState>1){if(this.dragState===1){let c={X:t.X-this.manager.width/2,Y:t.Y-this.manager.height/2};this.pan.translateX=(c.X-(this.pan.startX-this.manager.width/2))*1/this.scale,this.pan.translateY=(c.Y-(this.pan.startY-this.manager.height/2))*1/this.scale}else if(this.dragState===2){let c=this.coordinator.getTouchCenter(e);if(this.debugger?.show){this.debugger.DOM.center.style.top=`${c.Y-5}px`,this.debugger.DOM.center.style.left=`${c.X-5}px`,this.debugger.DOM.center.innerText=`${c.X.toFixed(2)},${c.Y.toFixed(2)}`;let m=this.coordinator.getBibiEventCoord(e,1);this.debugger.DOM.touch2.style.top=`${m.Y-10}px`,this.debugger.DOM.touch2.style.left=`${m.X-10}px`,this.debugger.DOM.touch2.innerText=`${m.X.toFixed(2)},${m.Y.toFixed(2)}`}c.X-=this.manager.width/2,c.Y-=this.manager.height/2;let l=-c.X/r;l+=c.X/this.scale,this.pinch.target.X+=l,c.X+=this.pinch.target.X*this.scale/this.pinch.startScale;let h=-c.Y/r;h+=c.Y/this.scale,this.pinch.target.Y+=h,c.Y+=this.pinch.target.Y*this.scale/this.pinch.startScale;let d=(c.X-(this.pan.startX-this.manager.width/2))*1/this.scale,u=(c.Y-(this.pan.startY-this.manager.height/2))*1/this.scale;this.pan.translateX=d,this.pan.translateY=u,this.debugger?.show&&(this.debugger.DOM.pinchTarget.style.left=`${this.pinch.target.X*this.scale/this.pinch.startScale-5+this.manager.width/2}px`,this.debugger.DOM.pinchTarget.style.top=`${this.pinch.target.Y*this.scale/this.pinch.startScale-5+this.manager.height/2}px`,this.debugger.DOM.pinchTarget.innerText=`${(this.pinch.target.X*this.scale/this.pinch.startScale).toFixed(2)},${(this.pinch.target.Y*this.scale/this.pinch.startScale).toFixed(2)}`)}let a=this.frameBounds.width/6,s=this.frameBounds.height/6;this.pan.translateX<-a&&(this.pan.overscrollX=-(a+this.pan.translateX),this.pan.translateX=-a),this.pan.translateY<-s&&(this.pan.overscrollY=-(s+this.pan.translateY),this.pan.translateY=-s),this.pan.translateX>a&&(this.pan.overscrollX=a-this.pan.translateX,this.pan.translateX=a),this.pan.translateY>s&&(this.pan.overscrollY=s-this.pan.translateY,this.pan.translateY=s),n=!0,this.debugger?.show&&(this.debugger.DOM.stats.innerText=`TX: ${this.pan.translateX.toFixed(2)}
TY: ${this.pan.translateY.toFixed(2)}
Zoom: ${this.scale.toFixed(2)}
Overscroll: ${this.pan.overscrollX.toFixed(2)},${this.pan.overscrollY.toFixed(2)}`)}if(n){this.manager.updateBookStyle();return}if(this.dragState>0&&this.pan.letItGo){this.pan.endX=t.X;let a=this.manager.currentSlide*(this.manager.width/this.manager.perPage),s=this.pan.endX-this.pan.startX,c=this.manager.rtl?a+s:a-s;cancelAnimationFrame(this.moveFrame),this.moveFrame=requestAnimationFrame(()=>{requestAnimationFrame(()=>{this.manager.spineElement.style.transform=`translate3d(${(this.manager.rtl?1:-1)*c}px, 0, 0)`})})}}dblclickHandler(e){clearTimeout(this.dtimer),this.pdblclick=!0,this.dtimer=window.setTimeout(()=>this.pdblclick=!1,200),!this.disableDblClick&&this.isScaled&&(this.scale=1)}get isScaled(){return this.scale>1}addTouch(e){e.touches=[{pageX:e.pageX,pageY:e.pageY}]}mousedownHandler(e){this.isScaled&&(this.addTouch(e),this.touchstartHandler(e))}mouseupHandler(e){this.isScaled&&this.touchendHandler(e)}mousemoveHandler(e){this.isScaled&&e.buttons>0&&(e.preventDefault(),this.addTouch(e),this.touchmoveHandler(e))}updateAfterDrag(){let e=(this.manager.rtl?-1:1)*(this.pan.endX-this.pan.startX),t=Math.abs(e);e>0&&t>this.manager.threshold&&this.manager.slength>this.manager.perPage?this.manager.listener("no_less",void 0):e<0&&t>this.manager.threshold&&this.manager.slength>this.manager.perPage&&this.manager.listener("no_more",void 0),this.manager.slideToCurrent(!0,!0)}};var Pn=(i=>(i.auto="auto",i.landscape="landscape",i.portrait="portrait",i))(Pn||{}),En=(i=>(i.auto="auto",i.both="both",i.none="none",i.landscape="landscape",i))(En||{}),Rn=class{constructor(e){this.shift=!0,this.spreads=[],this.nLandscape=0,this.index(e),this.testShift(e),console.log(`Indexed ${this.spreads.length} spreads for ${e.readingOrder.items.length} items`)}index(e,t=!1){this.nLandscape=0,e.readingOrder.items.forEach((o,n)=>{t||(e.readingOrder.items[n]=o.addProperties({number:n+1,isImage:o.type?.indexOf("image/")===0}));let r=o.properties?.otherProperties.orientation==="landscape";(!o.properties?.page||t)&&(o.properties=o.properties?.add({page:r?"center":((this.shift?0:1)+n-this.nLandscape)%2?e.metadata.readingProgression===O.rtl?"right":"left":e.metadata.readingProgression===O.rtl?"left":"right"})),(r||o.properties?.otherProperties.addBlank)&&this.nLandscape++}),t&&(this.spreads=[]),this.buildSpreads(e.readingOrder)}testShift(e){let t=!1;this.spreads.forEach((o,n)=>{if(o.length>1)return;let r=o[0],a=r.properties?.otherProperties.orientation;n===0&&(a==="landscape"||a!=="portrait"&&((r.width||0)>(r.height||0)||r.properties?.otherProperties.spread==="both"))&&(this.shift=!1),t&&r.properties?.page===we.center&&this.spreads[n-1][0].addProperties({addBlank:!0}),a==="portrait"&&r.properties?.page!=="center"&&r.properties?.otherProperties.number>1?t=!0:t=!1}),this.shift||this.index(e,!0)}buildSpreads(e){let t=[];e.items.forEach((o,n)=>{!n&&this.shift?this.spreads.push([o]):o.properties?.page===we.center?(t.length>0&&this.spreads.push(t),this.spreads.push([o]),t=[]):t.length>=2?(this.spreads.push(t),t=[o]):t.push(o)}),t.length>0&&this.spreads.push(t)}currentSpread(e,t){return this.spreads[Math.min(Math.floor(e/t),this.spreads.length-1)]}findByLink(e){return this.spreads.find(t=>t.includes(e))||void 0}};var td=8,id=5,mg=300,pg=15e3,gg=250,fg=150,yg=500,Tn=class{constructor(e,t,o,n,r,a){if(this.pool=new Map,this.blobs=new Map,this.inprogress=new Map,this.delayedShow=new Map,this.delayedTimeout=new Map,this.previousFrames=[],this.injector=null,this.width=0,this.height=0,this.transform="",this.currentSlide=0,this.spread=!0,this.orientationInternal=-1,this.container=e,this.positions=t,this.pub=o,this.injector=n??null,this.contentProtectionConfig=r||{},this.keyboardPeripheralsConfig=a||[],this.spreadPresentation=o.metadata.otherMetadata?.spread||En.auto,this.pub.metadata.effectiveReadingProgression!==O.rtl&&this.pub.metadata.effectiveReadingProgression!==O.ltr)throw Error("Unsupported reading progression for EPUB");this.spreader=new Rn(this.pub),this.containerHeightCached=e.clientHeight,this.bookElement=document.createElement("div"),this.bookElement.ariaLabel="Book",this.bookElement.tabIndex=-1,this.updateBookStyle(!0),this.spineElement=document.createElement("div"),this.spineElement.ariaLabel="Spine",this.bookElement.appendChild(this.spineElement),this.container.appendChild(this.bookElement),this.updateSpineStyle(!0),this.peripherals=new Cn(this),this.pub.readingOrder.items.forEach(s=>{let c=new wn(this.peripherals,this.pub.metadata.effectiveReadingProgression,s.href,this.contentProtectionConfig,this.keyboardPeripheralsConfig);this.spineElement.appendChild(c.element),this.pool.set(s.href,c),c.width=100/this.length*(s.properties?.otherProperties.orientation===Pn.landscape||s.properties?.otherProperties.addBlank?this.perPage:1),c.height=this.height})}set listener(e){this._listener=e}get listener(){return this._listener}get doNotDisturb(){return this.peripherals.pan.touchID>0}resizeHandler(e=!0,t=!0){this.currentSlide+this.perPage>this.length&&(this.currentSlide=this.length<=this.perPage?0:this.length-1),this.containerHeightCached=this.container.clientHeight,this.orientationInternal=-1,this.updateSpineStyle(!0),e&&(this.currentSlide=this.reAlign(),this.slideToCurrent(!t,t)),clearTimeout(this.resizeTimeout),this.resizeTimeout=window.setTimeout(()=>{this.pool.forEach((o,n)=>{let r=this.pub.readingOrder.items.findIndex(c=>c.href===n),a=this.pub.readingOrder.items[r];if(o.width=100/this.length*(a.properties?.otherProperties.orientation===Pn.landscape||a.properties?.otherProperties.addBlank?this.perPage:1),o.height=this.height,!o.loaded)return;let s=this.spreader.findByLink(a);o.update(this.spreadPosition(s,a))})},gg)}updateDimensions(){this.width=this.bookElement.clientWidth,this.height=this.bookElement.clientHeight}get rtl(){return this.pub.metadata.effectiveReadingProgression===O.rtl}get single(){return!this.spread||this.portrait}get perPage(){return this.spread&&!this.portrait?2:1}get threshold(){return 50}get portrait(){return this.spreadPresentation===En.none?!0:(this.orientationInternal===-1&&(this.orientationInternal=this.containerHeightCached>this.container.clientWidth?1:0),this.orientationInternal===1)}updateSpineStyle(e,t=!0){let o="0";this.updateDimensions(),this.perPage>1&&(o=`${this.width/2}px`);let n={transition:e?`all ${t?fg:yg}ms ease-out`:"all 0ms ease-out",marginRight:this.rtl?o:"0",marginLeft:this.rtl?"0":o,width:`${this.width/this.perPage*this.length}px`,transform:this.transform,contain:"content"};Object.assign(this.spineElement.style,n)}updateBookStyle(e=!1){if(e){let t={overflow:"hidden",direction:this.pub.metadata.effectiveReadingProgression,cursor:"",height:"100%",width:"100%",position:"relative",outline:"none",transition:this.peripherals?.dragState?"none":"transform .15s ease-in-out",touchAction:"none"};Object.assign(this.bookElement.style,t)}this.bookElement.style.transform=`scale(${this.peripherals?.scale||1})`+(this.peripherals?` translate3d(${this.peripherals.pan.translateX}px, ${this.peripherals.pan.translateY}px, 0px)`:"")}goTo(e){if(this.slength<=this.perPage)return;e=this.reAlign(e);let t=this.currentSlide;this.currentSlide=Math.min(Math.max(e,0),this.length-1),t!==this.currentSlide&&this.slideToCurrent(!1)}onChange(){this.peripherals.scale=1,this.updateBookStyle()}get offset(){return(this.rtl?1:-1)*this.currentSlide*(this.width/this.perPage)}get length(){if(this.single)return this.slength;let e=this.slength+this.nLandscape;return this.shift&&e%2===0?e+1:e}get slength(){return this.pub.readingOrder.items.length||0}get shift(){return this.spreader.shift}get nLandscape(){return this.spreader.nLandscape}setPerPage(e){e===null?this.spread=!0:e===1?this.spread=!1:this.spread=!0,requestAnimationFrame(()=>this.resizeHandler(!0))}slideToCurrent(e,t=!0){if(this.updateDimensions(),e)requestAnimationFrame(()=>{requestAnimationFrame(()=>{let o=`translate3d(${this.offset}px, 0, 0)`;this.spineElement.style.transform!==o&&(this.transform=o,this.updateSpineStyle(!0,t),this.deselect())})});else{let o=`translate3d(${this.offset}px, 0, 0)`;if(this.spineElement.style.transform===o)return;this.transform=o,this.updateSpineStyle(!1),this.deselect()}}bounce(e=!1){requestAnimationFrame(()=>{this.transform=`translate3d(${this.offset+50*(e?1:-1)}px, 0, 0)`,this.updateSpineStyle(!0,!0),setTimeout(()=>{this.transform=`translate3d(${this.offset}px, 0, 0)`,this.updateSpineStyle(!0,!0)},100)})}next(e=1){if(this.slength<=this.perPage)return!1;let t=this.currentSlide;return this.currentSlide=Math.min(this.currentSlide+e,this.length-1),this.perPage>1&&this.currentSlide%2&&this.currentSlide--,this.currentSlide===t&&(this.currentSlide+1,this.length),t!==this.currentSlide?(this.slideToCurrent(!0),this.onChange(),!0):(this.bounce(this.rtl),!1)}prev(e=1){if(this.slength<=this.perPage)return!1;let t=this.currentSlide;return this.currentSlide=Math.max(this.currentSlide-e,0),this.perPage>1&&this.currentSlide%2&&this.currentSlide++,t!==this.currentSlide?(this.slideToCurrent(!0),this.onChange(),!0):(this.bounce(!this.rtl),!1)}get ownerWindow(){return this.container.ownerDocument.defaultView||window}async destroy(){let e=this.inprogress.values(),t=e.next(),o=[];for(;t.value;)o.push(t.value),t=e.next();o.length>0&&await Promise.allSettled(o),this.inprogress.clear();let n=this.pool.values(),r=n.next();for(;r.value;)await r.value.destroy(),r=n.next();this.pool.clear(),this.blobs.forEach(a=>URL.revokeObjectURL(a)),this.injector?.dispose(),this.container.childNodes.forEach(a=>{(a.nodeType===Node.ELEMENT_NODE||a.nodeType===Node.TEXT_NODE)&&a.remove()})}makeSpread(e){return this.perPage<2?[this.pub.readingOrder.items[e]]:this.spreader.currentSpread(e,this.perPage)}reAlign(e=this.currentSlide){return e%2&&!this.single&&e++,e}spreadPosition(e,t){return this.perPage<2?we.center:e.length<2?we.center:t.href===e[0].href?this.rtl?we.right:we.left:this.rtl?we.left:we.right}async waitForItem(e){if(this.inprogress.has(e)&&await this.inprogress.get(e),this.delayedShow.has(e)){let t=this.delayedTimeout.get(e);t>0?clearTimeout(t):await this.delayedShow.get(e),this.delayedTimeout.set(e,0),this.delayedShow.delete(e)}}async cancelShowing(e){if(this.delayedShow.has(e)){let t=this.delayedTimeout.get(e);t>0&&clearTimeout(t),this.delayedShow.delete(e)}}async update(e,t,o,n=!1){let r=this.pub.readingOrder.items.findIndex(c=>c.href===t.href);if(r<0)throw Error("Href not found in reading order");this.currentSlide!==r&&(this.currentSlide=this.reAlign(r),this.slideToCurrent(!0));let a=this.makeSpread(this.currentSlide);this.perPage>1&&r++;for(let c of a)await this.waitForItem(c.href);let s=new Promise(async(c,l)=>{let h=[],d=[];this.positions.forEach((g,f)=>{(f>r+td||f<r-td)&&(h.includes(g.href)||h.push(g.href)),f<r+id&&f>r-id&&(d.includes(g.href)||d.push(g.href))}),h.forEach(async g=>{d.includes(g)||this.pool.has(g)&&(this.cancelShowing(g),await this.pool.get(g)?.unload())}),this.currentBaseURL!==void 0&&e.baseURL!==this.currentBaseURL&&(this.blobs.forEach(g=>URL.revokeObjectURL(g)),this.blobs.clear()),this.currentBaseURL=e.baseURL;let u=async g=>{let f=e.readingOrder.findIndexWithHref(g),y=e.readingOrder.items[f];if(y){if(!this.blobs.has(g)){let w=await new Ri(e,this.currentBaseURL||"",y,{injector:this.injector}).build(!0);this.blobs.set(g,w)}this.delayedShow.has(g)||this.delayedShow.set(g,new Promise((w,x)=>{let C=!1,T=window.setTimeout(async()=>{this.delayedTimeout.set(g,0);let Y=this.makeSpread(this.reAlign(f)),W=this.spreadPosition(Y,y),V=this.pool.get(g);await V.load(o,this.blobs.get(g)),this.peripherals.isScaled||await V.show(W),this.delayedShow.delete(g),C=!0,w()},mg);setTimeout(()=>{!C&&this.delayedShow.has(g)&&x(`Offscreen load timeout: ${g}`)},pg),this.delayedTimeout.set(g,T)}))}};try{await Promise.all(d.map(g=>u(g)))}catch(g){l(g)}let m=[];for(let g of a){let f=this.pool.get(g.href),y=this.blobs.get(g.href);y&&(this.cancelShowing(g.href),await f.load(o,y),await f.show(this.spreadPosition(a,g)),this.previousFrames.push(f),await f.activate(),m.push(f))}for(;this.previousFrames.length>0;){let g=this.previousFrames.shift();g&&!m.includes(g)&&await g.unfocus()}this.previousFrames=m;let p=this.container.ownerDocument.activeElement;p&&p.tagName==="IFRAME"&&!m.some(g=>g.iframe===p)&&m[0]?.iframe.focus({preventScroll:!0}),c()});for(let c of a)this.inprogress.set(c.href,s);await s;for(let c of a)this.inprogress.delete(c.href)}get currentFrames(){if(this.perPage<2){let e=this.pub.readingOrder.items[this.currentSlide];return[this.pool.get(e.href)]}return this.spreader.currentSpread(this.currentSlide,this.perPage).map(e=>this.pool.get(e.href))}get currentBounds(){let e={x:0,y:0,width:0,height:0,top:0,right:0,bottom:0,left:0,toJSON(){return this}};return this.currentFrames.forEach(t=>{if(!t)return;let o=t.realSize;e.x=Math.min(e.x,o.x),e.y=Math.min(e.y,o.y),e.width+=o.width,e.height=Math.max(e.height,o.height),e.top=Math.min(e.top,o.top),e.right=Math.min(e.right,o.right),e.bottom=Math.min(e.bottom,o.bottom),e.left=Math.min(e.left,o.left)}),e}get viewport(){let e={readingOrder:[],progressions:new Map,positions:null};return(this.perPage<2?[this.pub.readingOrder.items[this.currentSlide]]:this.spreader.currentSpread(this.currentSlide,this.perPage)).forEach(t=>{e.readingOrder.push(t.href),e.progressions.set(t.href,{start:0,end:1})}),e.positions=this.getCurrentNumbers(),e}getCurrentNumbers(){if(this.perPage<2)return[this.pub.readingOrder.items[this.currentSlide].properties?.otherProperties.number];let e=this.spreader.currentSpread(this.currentSlide,this.perPage);return e.length>1?[e[0].properties?.otherProperties.number,e[e.length-1].properties?.otherProperties.number]:[e[0].properties?.otherProperties.number]}deselect(){this.currentFrames?.forEach(e=>e?.deselect())}evict(e){if(this.pool.has(e))return;let t=this.blobs.get(e);t&&(URL.revokeObjectURL(t),this.blobs.delete(e))}};var Zt=class i{constructor(e={}){this.backgroundColor=fe(e.backgroundColor),this.blendFilter=J(e.blendFilter),this.constraint=N(e.constraint),this.columnCount=N(e.columnCount),this.darkenFilter=Et(e.darkenFilter),this.deprecatedFontSize=J(e.deprecatedFontSize),this.fontFamily=fe(e.fontFamily),this.fontSize=Tt(e.fontSize,Yt.range),this.fontSizeNormalize=J(e.fontSizeNormalize),this.fontOpticalSizing=J(e.fontOpticalSizing),this.fontWeight=Tt(e.fontWeight,Xt.range),this.fontWidth=Tt(e.fontWidth,qt.range),this.hyphens=J(e.hyphens),this.invertFilter=Et(e.invertFilter),this.invertGaijiFilter=Et(e.invertGaijiFilter),this.iOSPatch=J(e.iOSPatch),this.iPadOSPatch=J(e.iPadOSPatch),this.letterSpacing=N(e.letterSpacing),this.ligatures=J(e.ligatures),this.lineHeight=N(e.lineHeight),this.linkColor=fe(e.linkColor),this.noRuby=J(e.noRuby),this.pageGutter=N(e.pageGutter),this.paragraphIndent=N(e.paragraphIndent),this.paragraphSpacing=N(e.paragraphSpacing),this.scroll=J(e.scroll),this.scrollPaddingTop=N(e.scrollPaddingTop),this.scrollPaddingBottom=N(e.scrollPaddingBottom),this.scrollPaddingLeft=N(e.scrollPaddingLeft),this.scrollPaddingRight=N(e.scrollPaddingRight),this.selectionBackgroundColor=fe(e.selectionBackgroundColor),this.selectionTextColor=fe(e.selectionTextColor),this.textAlign=sn(e.textAlign,Pt),this.textColor=fe(e.textColor),this.textNormalization=J(e.textNormalization),this.visitedColor=fe(e.visitedColor),this.wordSpacing=N(e.wordSpacing),this.optimalLineLength=N(e.optimalLineLength),this.maximalLineLength=N(e.maximalLineLength),this.minimalLineLength=N(e.minimalLineLength)}static serialize(e){let{...t}=e;return JSON.stringify(t)}static deserialize(e){try{let t=JSON.parse(e);return new i(t)}catch(t){return console.error("Failed to deserialize preferences:",t),null}}merging(e){let t={...this};for(let o of Object.keys(e))e[o]!==void 0&&(o!=="maximalLineLength"||e[o]===null||e[o]>=(e.optimalLineLength??t.optimalLineLength??65))&&(o!=="minimalLineLength"||e[o]===null||e[o]<=(e.optimalLineLength??t.optimalLineLength??65))&&(t[o]=e[o]);return new i(t)}};var Fn=class{constructor(e){this.backgroundColor=fe(e.backgroundColor)||null,this.blendFilter=J(e.blendFilter)??!1,this.constraint=N(e.constraint)||0,this.columnCount=N(e.columnCount)||null,this.darkenFilter=Et(e.darkenFilter)??!1,this.deprecatedFontSize=J(e.deprecatedFontSize),(this.deprecatedFontSize===!1||this.deprecatedFontSize===null)&&(this.deprecatedFontSize=!CSS.supports("zoom","1")),this.fontFamily=fe(e.fontFamily)||null,this.fontSize=Tt(e.fontSize,Yt.range)||1,this.fontSizeNormalize=J(e.fontSizeNormalize)??!1,this.fontOpticalSizing=J(e.fontOpticalSizing)??null,this.fontWeight=Tt(e.fontWeight,Xt.range)||null,this.fontWidth=Tt(e.fontWidth,qt.range)||null,this.hyphens=J(e.hyphens)??null,this.invertFilter=Et(e.invertFilter)??!1,this.invertGaijiFilter=Et(e.invertGaijiFilter)??!1,this.iOSPatch=e.iOSPatch===!1?!1:(Ve.OS.iOS||Ve.OS.iPadOS)&&Ve.iOSRequest==="mobile",this.iPadOSPatch=e.iPadOSPatch===!1?!1:Ve.OS.iPadOS&&Ve.iOSRequest==="desktop",this.letterSpacing=N(e.letterSpacing)||null,this.ligatures=J(e.ligatures)??null,this.lineHeight=N(e.lineHeight)||null,this.linkColor=fe(e.linkColor)||null,this.noRuby=J(e.noRuby)??!1,this.pageGutter=ln(N(e.pageGutter),20),this.paragraphIndent=N(e.paragraphIndent)??null,this.paragraphSpacing=N(e.paragraphSpacing)??null,this.scroll=J(e.scroll)??!1,this.scrollPaddingTop=N(e.scrollPaddingTop)??null,this.scrollPaddingBottom=N(e.scrollPaddingBottom)??null,this.scrollPaddingLeft=N(e.scrollPaddingLeft)??null,this.scrollPaddingRight=N(e.scrollPaddingRight)??null,this.selectionBackgroundColor=fe(e.selectionBackgroundColor)||null,this.selectionTextColor=fe(e.selectionTextColor)||null,this.textAlign=sn(e.textAlign,Pt)||null,this.textColor=fe(e.textColor)||null,this.textNormalization=J(e.textNormalization)??!1,this.visitedColor=fe(e.visitedColor)||null,this.wordSpacing=N(e.wordSpacing)||null,this.optimalLineLength=N(e.optimalLineLength)||65,this.maximalLineLength=ln(Bh(e.maximalLineLength,this.optimalLineLength),80),this.minimalLineLength=ln(Wh(e.minimalLineLength,this.optimalLineLength),40),this.experiments=jh(e.experiments)||null}};var Sg="#FFFFFF",bg="#121212",_g="#0000EE",vg="#551A8B",wg="#b4d8fe",xg="inherit",Qt={backgroundColor:Sg,textColor:bg,linkColor:_g,visitedColor:vg,selectionBackgroundColor:wg,selectionTextColor:xg};var lo=class{constructor(e,t,o){this.preferences=new Zt({...e}),this.settings=t,this.metadata=o,this.layout=this.metadata?.effectiveLayout||v.reflowable}clear(){this.preferences=new Zt({backgroundColor:null,blendFilter:null,columnCount:null,constraint:null,darkenFilter:null,deprecatedFontSize:null,fontFamily:null,fontSize:null,fontSizeNormalize:null,fontOpticalSizing:null,fontWeight:null,fontWidth:null,hyphens:null,invertFilter:null,invertGaijiFilter:null,iOSPatch:null,iPadOSPatch:null,letterSpacing:null,ligatures:null,lineHeight:null,linkColor:null,maximalLineLength:null,minimalLineLength:null,noRuby:null,optimalLineLength:null,pageGutter:null,paragraphIndent:null,paragraphSpacing:null,scroll:null,scrollPaddingTop:null,scrollPaddingBottom:null,scrollPaddingLeft:null,scrollPaddingRight:null,selectionBackgroundColor:null,selectionTextColor:null,textAlign:null,textColor:null,textNormalization:null,visitedColor:null,wordSpacing:null})}updatePreference(e,t){this.preferences[e]=t}get backgroundColor(){return new re({initialValue:this.preferences.backgroundColor,effectiveValue:this.settings.backgroundColor||Qt.backgroundColor,isEffective:this.preferences.backgroundColor!==null,onChange:e=>{this.updatePreference("backgroundColor",e??null)}})}get blendFilter(){return new Oe({initialValue:this.preferences.blendFilter,effectiveValue:this.settings.blendFilter||!1,isEffective:this.preferences.blendFilter!==null,onChange:e=>{this.updatePreference("blendFilter",e??null)}})}get columnCount(){return new re({initialValue:this.preferences.columnCount,effectiveValue:this.settings.columnCount||null,isEffective:this.layout!==v.fixed&&!this.settings.scroll,onChange:e=>{this.updatePreference("columnCount",e??null)}})}get constraint(){return new re({initialValue:this.preferences.constraint,effectiveValue:this.preferences.constraint||0,isEffective:!0,onChange:e=>{this.updatePreference("constraint",e??null)}})}get darkenFilter(){return new me({initialValue:typeof this.preferences.darkenFilter=="boolean"?100:this.preferences.darkenFilter,effectiveValue:typeof this.settings.darkenFilter=="boolean"?100:this.settings.darkenFilter||0,isEffective:this.settings.darkenFilter!==null,onChange:e=>{this.updatePreference("darkenFilter",e??null)},supportedRange:Kt.range,step:Kt.step})}get deprecatedFontSize(){return new Oe({initialValue:this.preferences.deprecatedFontSize,effectiveValue:CSS.supports("zoom","1")?this.settings.deprecatedFontSize||!1:!0,isEffective:this.layout!==v.fixed,onChange:e=>{this.updatePreference("deprecatedFontSize",e??null)}})}get fontFamily(){return new re({initialValue:this.preferences.fontFamily,effectiveValue:this.settings.fontFamily||null,isEffective:this.layout!==v.fixed,onChange:e=>{this.updatePreference("fontFamily",e??null)}})}get fontSize(){return new me({initialValue:this.preferences.fontSize,effectiveValue:this.settings.fontSize||1,isEffective:this.layout!==v.fixed,onChange:e=>{this.updatePreference("fontSize",e??null)},supportedRange:Yt.range,step:Yt.step})}get fontSizeNormalize(){return new Oe({initialValue:this.preferences.fontSizeNormalize,effectiveValue:this.settings.fontSizeNormalize||!1,isEffective:this.layout!==v.fixed&&this.preferences.fontSizeNormalize!==null,onChange:e=>{this.updatePreference("fontSizeNormalize",e??null)}})}get fontOpticalSizing(){return new Oe({initialValue:this.preferences.fontOpticalSizing,effectiveValue:this.settings.fontOpticalSizing||!0,isEffective:this.layout!==v.fixed&&this.preferences.fontOpticalSizing!==null,onChange:e=>{this.updatePreference("fontOpticalSizing",e??null)}})}get fontWeight(){return new me({initialValue:this.preferences.fontWeight,effectiveValue:this.settings.fontWeight||400,isEffective:this.layout!==v.fixed&&this.preferences.fontWeight!==null,onChange:e=>{this.updatePreference("fontWeight",e??null)},supportedRange:Xt.range,step:Xt.step})}get fontWidth(){return new me({initialValue:this.preferences.fontWidth,effectiveValue:this.settings.fontWidth||100,isEffective:this.layout!==v.fixed&&this.preferences.fontWidth!==null,onChange:e=>{this.updatePreference("fontWidth",e??null)},supportedRange:qt.range,step:qt.step})}get hyphens(){return new Oe({initialValue:this.preferences.hyphens,effectiveValue:this.settings.hyphens||!1,isEffective:this.layout!==v.fixed&&this.metadata?.effectiveReadingProgression===O.ltr&&this.preferences.hyphens!==null,onChange:e=>{this.updatePreference("hyphens",e??null)}})}get invertFilter(){return new me({initialValue:typeof this.preferences.invertFilter=="boolean"?100:this.preferences.invertFilter,effectiveValue:typeof this.settings.invertFilter=="boolean"?100:this.settings.invertFilter||0,isEffective:this.settings.invertFilter!==null,onChange:e=>{this.updatePreference("invertFilter",e??null)},supportedRange:Kt.range,step:Kt.step})}get invertGaijiFilter(){return new me({initialValue:typeof this.preferences.invertGaijiFilter=="boolean"?100:this.preferences.invertGaijiFilter,effectiveValue:typeof this.settings.invertGaijiFilter=="boolean"?100:this.settings.invertGaijiFilter||0,isEffective:this.preferences.invertGaijiFilter!==null,onChange:e=>{this.updatePreference("invertGaijiFilter",e??null)},supportedRange:Kt.range,step:Kt.step})}get iOSPatch(){return new Oe({initialValue:this.preferences.iOSPatch,effectiveValue:this.settings.iOSPatch||!1,isEffective:this.layout!==v.fixed,onChange:e=>{this.updatePreference("iOSPatch",e??null)}})}get iPadOSPatch(){return new Oe({initialValue:this.preferences.iPadOSPatch,effectiveValue:this.settings.iPadOSPatch||!1,isEffective:this.layout!==v.fixed,onChange:e=>{this.updatePreference("iPadOSPatch",e??null)}})}get letterSpacing(){return new me({initialValue:this.preferences.letterSpacing,effectiveValue:this.settings.letterSpacing||0,isEffective:this.layout!==v.fixed&&this.preferences.letterSpacing!==null,onChange:e=>{this.updatePreference("letterSpacing",e??null)},supportedRange:sa.range,step:sa.step})}get ligatures(){return new Oe({initialValue:this.preferences.ligatures,effectiveValue:this.settings.ligatures||!0,isEffective:(()=>{if(this.preferences.ligatures===null||this.layout===v.fixed)return!1;let e=this.metadata?.languages?.[0]?.toLowerCase();return!(e&&["zh","ja","ko","mn-mong"].some(t=>e.startsWith(t)))})(),onChange:e=>{this.updatePreference("ligatures",e??null)}})}get lineHeight(){return new me({initialValue:this.preferences.lineHeight,effectiveValue:this.settings.lineHeight,isEffective:this.layout!==v.fixed&&this.preferences.lineHeight!==null,onChange:e=>{this.updatePreference("lineHeight",e??null)},supportedRange:la.range,step:la.step})}get linkColor(){return new re({initialValue:this.preferences.linkColor,effectiveValue:this.settings.linkColor||Qt.linkColor,isEffective:this.layout!==v.fixed&&this.preferences.linkColor!==null,onChange:e=>{this.updatePreference("linkColor",e??null)}})}get maximalLineLength(){return new me({initialValue:this.preferences.maximalLineLength,effectiveValue:this.settings.maximalLineLength,isEffective:this.layout!==v.fixed,onChange:e=>{this.updatePreference("maximalLineLength",e)},supportedRange:$t.range,step:$t.step})}get minimalLineLength(){return new me({initialValue:this.preferences.minimalLineLength,effectiveValue:this.settings.minimalLineLength,isEffective:this.layout!==v.fixed,onChange:e=>{this.updatePreference("minimalLineLength",e)},supportedRange:$t.range,step:$t.step})}get noRuby(){return new Oe({initialValue:this.preferences.noRuby,effectiveValue:this.settings.noRuby||!1,isEffective:this.layout!==v.fixed&&this.metadata?.languages?.includes("ja")||!1,onChange:e=>{this.updatePreference("noRuby",e??null)}})}get optimalLineLength(){return new me({initialValue:this.preferences.optimalLineLength,effectiveValue:this.settings.optimalLineLength,isEffective:this.layout!==v.fixed,onChange:e=>{this.updatePreference("optimalLineLength",e)},supportedRange:$t.range,step:$t.step})}get pageGutter(){return new re({initialValue:this.preferences.pageGutter,effectiveValue:this.settings.pageGutter,isEffective:this.layout!==v.fixed&&!this.settings.scroll,onChange:e=>{this.updatePreference("pageGutter",e??null)}})}get paragraphIndent(){return new me({initialValue:this.preferences.paragraphIndent,effectiveValue:this.settings.paragraphIndent||0,isEffective:this.layout!==v.fixed&&this.preferences.paragraphIndent!==null,onChange:e=>{this.updatePreference("paragraphIndent",e??null)},supportedRange:ca.range,step:ca.step})}get paragraphSpacing(){return new me({initialValue:this.preferences.paragraphSpacing,effectiveValue:this.settings.paragraphSpacing||0,isEffective:this.layout!==v.fixed&&this.preferences.paragraphSpacing!==null,onChange:e=>{this.updatePreference("paragraphSpacing",e??null)},supportedRange:ha.range,step:ha.step})}get scroll(){return new Oe({initialValue:this.preferences.scroll,effectiveValue:this.settings.scroll||!1,isEffective:this.layout!==v.fixed,onChange:e=>{this.updatePreference("scroll",e??null)}})}get scrollPaddingTop(){return new re({initialValue:this.preferences.scrollPaddingTop,effectiveValue:this.settings.scrollPaddingTop||0,isEffective:this.layout!==v.fixed&&!!this.settings.scroll&&this.preferences.scrollPaddingTop!==null,onChange:e=>{this.updatePreference("scrollPaddingTop",e??null)}})}get scrollPaddingBottom(){return new re({initialValue:this.preferences.scrollPaddingBottom,effectiveValue:this.settings.scrollPaddingBottom||0,isEffective:this.layout!==v.fixed&&!!this.settings.scroll&&this.preferences.scrollPaddingBottom!==null,onChange:e=>{this.updatePreference("scrollPaddingBottom",e??null)}})}get scrollPaddingLeft(){return new re({initialValue:this.preferences.scrollPaddingLeft,effectiveValue:this.settings.scrollPaddingLeft||0,isEffective:this.layout!==v.fixed&&!!this.settings.scroll&&this.preferences.scrollPaddingLeft!==null,onChange:e=>{this.updatePreference("scrollPaddingLeft",e??null)}})}get scrollPaddingRight(){return new re({initialValue:this.preferences.scrollPaddingRight,effectiveValue:this.settings.scrollPaddingRight||0,isEffective:this.layout!==v.fixed&&!!this.settings.scroll&&this.preferences.scrollPaddingRight!==null,onChange:e=>{this.updatePreference("scrollPaddingRight",e??null)}})}get selectionBackgroundColor(){return new re({initialValue:this.preferences.selectionBackgroundColor,effectiveValue:this.settings.selectionBackgroundColor||Qt.selectionBackgroundColor,isEffective:this.layout!==v.fixed&&this.preferences.selectionBackgroundColor!==null,onChange:e=>{this.updatePreference("selectionBackgroundColor",e??null)}})}get selectionTextColor(){return new re({initialValue:this.preferences.selectionTextColor,effectiveValue:this.settings.selectionTextColor||Qt.selectionTextColor,isEffective:this.layout!==v.fixed&&this.preferences.selectionTextColor!==null,onChange:e=>{this.updatePreference("selectionTextColor",e??null)}})}get textAlign(){return new cn({initialValue:this.preferences.textAlign,effectiveValue:this.settings.textAlign||Pt.start,isEffective:this.layout!==v.fixed&&this.preferences.textAlign!==null,onChange:e=>{this.updatePreference("textAlign",e??null)},supportedValues:Object.values(Pt)})}get textColor(){return new re({initialValue:this.preferences.textColor,effectiveValue:this.settings.textColor||Qt.textColor,isEffective:this.layout!==v.fixed&&this.preferences.textColor!==null,onChange:e=>{this.updatePreference("textColor",e??null)}})}get textNormalization(){return new Oe({initialValue:this.preferences.textNormalization,effectiveValue:this.settings.textNormalization||!1,isEffective:this.layout!==v.fixed,onChange:e=>{this.updatePreference("textNormalization",e??null)}})}get visitedColor(){return new re({initialValue:this.preferences.visitedColor,effectiveValue:this.settings.visitedColor||Qt.visitedColor,isEffective:this.layout!==v.fixed&&this.preferences.visitedColor!==null,onChange:e=>{this.updatePreference("visitedColor",e??null)}})}get wordSpacing(){return new me({initialValue:this.preferences.wordSpacing,effectiveValue:this.settings.wordSpacing||0,isEffective:this.layout!==v.fixed&&this.preferences.wordSpacing!==null,onChange:e=>{this.updatePreference("wordSpacing",e??null)},supportedRange:da.range,step:da.step})}};function ei(i){let e=getComputedStyle(i),t=parseFloat(e.paddingLeft||"0"),o=parseFloat(e.paddingRight||"0");return i.clientWidth-t-o}function od(i){let e=getComputedStyle(i),t=parseFloat(e.paddingTop||"0"),o=parseFloat(e.paddingBottom||"0");return i.clientHeight-t-o}var Pi=class extends ao{constructor(e){super(),this.a11yNormalize=e.a11yNormalize??null,this.backgroundColor=e.backgroundColor??null,this.blendFilter=e.blendFilter??null,this.bodyHyphens=e.bodyHyphens??null,this.colCount=e.colCount??null,this.darkenFilter=e.darkenFilter??null,this.deprecatedFontSize=e.deprecatedFontSize??null,this.fontFamily=e.fontFamily??null,this.fontOpticalSizing=e.fontOpticalSizing??null,this.fontSize=e.fontSize??null,this.fontSizeNormalize=e.fontSizeNormalize??null,this.fontWeight=e.fontWeight??null,this.fontWidth=e.fontWidth??null,this.invertFilter=e.invertFilter??null,this.invertGaijiFilter=e.invertGaijiFilter??null,this.iOSPatch=e.iOSPatch??null,this.iPadOSPatch=e.iPadOSPatch??null,this.letterSpacing=e.letterSpacing??null,this.ligatures=e.ligatures??null,this.lineHeight=e.lineHeight??null,this.lineLength=e.lineLength??null,this.linkColor=e.linkColor??null,this.noRuby=e.noRuby??null,this.paraIndent=e.paraIndent??null,this.paraSpacing=e.paraSpacing??null,this.selectionBackgroundColor=e.selectionBackgroundColor??null,this.selectionTextColor=e.selectionTextColor??null,this.textAlign=e.textAlign??null,this.textColor=e.textColor??null,this.view=e.view??null,this.visitedColor=e.visitedColor??null,this.wordSpacing=e.wordSpacing??null}toCSSProperties(){let e={};return this.a11yNormalize&&(e["--USER__a11yNormalize"]=this.toFlag("a11y")),this.backgroundColor&&(e["--USER__backgroundColor"]=this.backgroundColor),this.blendFilter&&(e["--USER__blendFilter"]=this.toFlag("blend")),this.bodyHyphens&&(e["--USER__bodyHyphens"]=this.bodyHyphens),this.colCount&&(e["--USER__colCount"]=this.toUnitless(this.colCount)),this.darkenFilter===!0?e["--USER__darkenFilter"]=this.toFlag("darken"):typeof this.darkenFilter=="number"&&(e["--USER__darkenFilter"]=this.toPercentage(this.darkenFilter)),this.deprecatedFontSize&&(e["--USER__fontSizeImplementation"]=this.toFlag("deprecatedFontSize")),this.fontFamily&&(e["--USER__fontFamily"]=this.fontFamily),this.fontOpticalSizing!=null&&(e["--USER__fontOpticalSizing"]=this.fontOpticalSizing),this.fontSize!=null&&(e["--USER__fontSize"]=this.toPercentage(this.fontSize,!0)),this.fontSizeNormalize&&(e["--USER__fontSizeNormalize"]=this.toFlag("normalize")),this.fontWeight!=null&&(e["--USER__fontWeight"]=this.toUnitless(this.fontWeight)),this.fontWidth!=null&&(e["--USER__fontWidth"]=typeof this.fontWidth=="string"?this.fontWidth:this.toUnitless(this.fontWidth)),this.invertFilter===!0?e["--USER__invertFilter"]=this.toFlag("invert"):typeof this.invertFilter=="number"&&(e["--USER__invertFilter"]=this.toPercentage(this.invertFilter)),this.invertGaijiFilter===!0?e["--USER__invertGaiji"]=this.toFlag("invertGaiji"):typeof this.invertGaijiFilter=="number"&&(e["--USER__invertGaiji"]=this.toPercentage(this.invertGaijiFilter)),this.iOSPatch&&(e["--USER__iOSPatch"]=this.toFlag("iOSPatch")),this.iPadOSPatch&&(e["--USER__iPadOSPatch"]=this.toFlag("iPadOSPatch")),this.letterSpacing!=null&&(e["--USER__letterSpacing"]=this.toRem(this.letterSpacing)),this.ligatures&&(e["--USER__ligatures"]=this.ligatures),this.lineHeight!=null&&(e["--USER__lineHeight"]=this.toUnitless(this.lineHeight)),this.lineLength!=null&&(e["--USER__lineLength"]=this.toPx(this.lineLength)),this.linkColor&&(e["--USER__linkColor"]=this.linkColor),this.noRuby&&(e["--USER__noRuby"]=this.toFlag("noRuby")),this.paraIndent!=null&&(e["--USER__paraIndent"]=this.toRem(this.paraIndent)),this.paraSpacing!=null&&(e["--USER__paraSpacing"]=this.toRem(this.paraSpacing)),this.selectionBackgroundColor&&(e["--USER__selectionBackgroundColor"]=this.selectionBackgroundColor),this.selectionTextColor&&(e["--USER__selectionTextColor"]=this.selectionTextColor),this.textAlign&&(e["--USER__textAlign"]=this.textAlign),this.textColor&&(e["--USER__textColor"]=this.textColor),this.view&&(e["--USER__view"]=this.toFlag(this.view)),this.visitedColor&&(e["--USER__visitedColor"]=this.visitedColor),this.wordSpacing!=null&&(e["--USER__wordSpacing"]=this.toRem(this.wordSpacing)),e}},zn=class extends ao{constructor(e){super(),this.backgroundColor=e.backgroundColor??null,this.baseFontFamily=e.baseFontFamily??null,this.baseFontSize=e.baseFontSize??null,this.baseLineHeight=e.baseLineHeight??null,this.boxSizingMedia=e.boxSizingMedia??null,this.boxSizingTable=e.boxSizingTable??null,this.colWidth=e.colWidth??null,this.colCount=e.colCount??null,this.colGap=e.colGap??null,this.codeFontFamily=e.codeFontFamily??null,this.compFontFamily=e.compFontFamily??null,this.defaultLineLength=e.defaultLineLength??null,this.flowSpacing=e.flowSpacing??null,this.humanistTf=e.humanistTf??null,this.linkColor=e.linkColor??null,this.maxMediaWidth=e.maxMediaWidth??null,this.maxMediaHeight=e.maxMediaHeight??null,this.modernTf=e.modernTf??null,this.monospaceTf=e.monospaceTf??null,this.noOverflow=e.noOverflow??null,this.noVerticalPagination=e.noVerticalPagination??null,this.oldStyleTf=e.oldStyleTf??null,this.pageGutter=e.pageGutter??null,this.paraIndent=e.paraIndent??null,this.paraSpacing=e.paraSpacing??null,this.primaryColor=e.primaryColor??null,this.scrollPaddingBottom=e.scrollPaddingBottom??null,this.scrollPaddingLeft=e.scrollPaddingLeft??null,this.scrollPaddingRight=e.scrollPaddingRight??null,this.scrollPaddingTop=e.scrollPaddingTop??null,this.sansSerifJa=e.sansSerifJa??null,this.sansSerifJaV=e.sansSerifJaV??null,this.sansTf=e.sansTf??null,this.secondaryColor=e.secondaryColor??null,this.selectionBackgroundColor=e.selectionBackgroundColor??null,this.selectionTextColor=e.selectionTextColor??null,this.serifJa=e.serifJa??null,this.serifJaV=e.serifJaV??null,this.textColor=e.textColor??null,this.typeScale=e.typeScale??null,this.visitedColor=e.visitedColor??null,this.experiments=e.experiments??null}toCSSProperties(){let e={};return this.backgroundColor&&(e["--RS__backgroundColor"]=this.backgroundColor),this.baseFontFamily&&(e["--RS__baseFontFamily"]=this.baseFontFamily),this.baseFontSize!=null&&(e["--RS__baseFontSize"]=this.toRem(this.baseFontSize)),this.baseLineHeight!=null&&(e["--RS__baseLineHeight"]=this.toUnitless(this.baseLineHeight)),this.boxSizingMedia&&(e["--RS__boxSizingMedia"]=this.boxSizingMedia),this.boxSizingTable&&(e["--RS__boxSizingTable"]=this.boxSizingTable),this.colWidth!=null&&(e["--RS__colWidth"]=this.colWidth),this.colCount!=null&&(e["--RS__colCount"]=this.toUnitless(this.colCount)),this.colGap!=null&&(e["--RS__colGap"]=this.toPx(this.colGap)),this.codeFontFamily&&(e["--RS__codeFontFamily"]=this.codeFontFamily),this.compFontFamily&&(e["--RS__compFontFamily"]=this.compFontFamily),this.defaultLineLength!=null&&(e["--RS__defaultLineLength"]=this.toPx(this.defaultLineLength)),this.flowSpacing!=null&&(e["--RS__flowSpacing"]=this.toRem(this.flowSpacing)),this.humanistTf&&(e["--RS__humanistTf"]=this.humanistTf),this.linkColor&&(e["--RS__linkColor"]=this.linkColor),this.maxMediaWidth&&(e["--RS__maxMediaWidth"]=this.toVw(this.maxMediaWidth)),this.maxMediaHeight&&(e["--RS__maxMediaHeight"]=this.toVh(this.maxMediaHeight)),this.modernTf&&(e["--RS__modernTf"]=this.modernTf),this.monospaceTf&&(e["--RS__monospaceTf"]=this.monospaceTf),this.noOverflow&&(e["--RS__disableOverflow"]=this.toFlag("noOverflow")),this.noVerticalPagination&&(e["--RS__disablePagination"]=this.toFlag("noVerticalPagination")),this.oldStyleTf&&(e["--RS__oldStyleTf"]=this.oldStyleTf),this.pageGutter!=null&&(e["--RS__pageGutter"]=this.toPx(this.pageGutter)),this.paraIndent!=null&&(e["--RS__paraIndent"]=this.toRem(this.paraIndent)),this.paraSpacing!=null&&(e["--RS__paraSpacing"]=this.toRem(this.paraSpacing)),this.primaryColor&&(e["--RS__primaryColor"]=this.primaryColor),this.sansSerifJa&&(e["--RS__sans-serif-ja"]=this.sansSerifJa),this.sansSerifJaV&&(e["--RS__sans-serif-ja-v"]=this.sansSerifJaV),this.sansTf&&(e["--RS__sansTf"]=this.sansTf),this.scrollPaddingBottom!=null&&(e["--RS__scrollPaddingBottom"]=this.toPx(this.scrollPaddingBottom)),this.scrollPaddingLeft!=null&&(e["--RS__scrollPaddingLeft"]=this.toPx(this.scrollPaddingLeft)),this.scrollPaddingRight!=null&&(e["--RS__scrollPaddingRight"]=this.toPx(this.scrollPaddingRight)),this.scrollPaddingTop!=null&&(e["--RS__scrollPaddingTop"]=this.toPx(this.scrollPaddingTop)),this.secondaryColor&&(e["--RS__secondaryColor"]=this.secondaryColor),this.selectionBackgroundColor&&(e["--RS__selectionBackgroundColor"]=this.selectionBackgroundColor),this.selectionTextColor&&(e["--RS__selectionTextColor"]=this.selectionTextColor),this.serifJa&&(e["--RS__serif-ja"]=this.serifJa),this.serifJaV&&(e["--RS__serif-ja-v"]=this.serifJaV),this.textColor&&(e["--RS__textColor"]=this.textColor),this.typeScale&&(e["--RS__typeScale"]=this.toUnitless(this.typeScale)),this.visitedColor&&(e["--RS__visitedColor"]=this.visitedColor),this.experiments&&this.experiments.forEach(t=>{e["--RS__"+t]=an[t].value}),e}};var Ln=class{constructor(e){this.rsProperties=e.rsProperties,this.userProperties=e.userProperties,this.lineLengths=e.lineLengths,this.container=e.container,this.containerParent=e.container.parentElement||document.documentElement,this.constraint=e.constraint,this.isCJKVertical=e.isCJKVertical??!1,this.cachedColCount=e.userProperties.colCount,this.effectiveContainerWidth=ei(this.containerParent)}update(e){this.cachedColCount=e.columnCount,e.constraint!==this.constraint&&(this.constraint=e.constraint),e.pageGutter!==this.rsProperties.pageGutter&&(this.rsProperties.pageGutter=e.pageGutter),e.scrollPaddingBottom!==this.rsProperties.scrollPaddingBottom&&(this.rsProperties.scrollPaddingBottom=e.scrollPaddingBottom),e.scrollPaddingLeft!==this.rsProperties.scrollPaddingLeft&&(this.rsProperties.scrollPaddingLeft=e.scrollPaddingLeft),e.scrollPaddingRight!==this.rsProperties.scrollPaddingRight&&(this.rsProperties.scrollPaddingRight=e.scrollPaddingRight),e.scrollPaddingTop!==this.rsProperties.scrollPaddingTop&&(this.rsProperties.scrollPaddingTop=e.scrollPaddingTop),e.experiments!==this.rsProperties.experiments&&(this.rsProperties.experiments=e.experiments),this.lineLengths.update({fontFace:e.fontFamily,letterSpacing:e.letterSpacing,padding:e.scroll?(e.scrollPaddingLeft||0)+(e.scrollPaddingRight||0):(e.pageGutter||0)*2,wordSpacing:e.wordSpacing,optimalChars:e.optimalLineLength,minChars:e.minimalLineLength,maxChars:e.maximalLineLength});let t=this.updateLayout(e.fontSize,e.deprecatedFontSize||e.iOSPatch,e.scroll,e.columnCount);t?.effectiveContainerWidth&&(this.effectiveContainerWidth=t?.effectiveContainerWidth);let o={a11yNormalize:e.textNormalization,backgroundColor:e.backgroundColor,blendFilter:e.blendFilter,bodyHyphens:typeof e.hyphens!="boolean"?null:e.hyphens?"auto":"none",colCount:t?.colCount,darkenFilter:e.darkenFilter,deprecatedFontSize:e.deprecatedFontSize,fontFamily:e.fontFamily,fontOpticalSizing:typeof e.fontOpticalSizing!="boolean"?null:e.fontOpticalSizing?"auto":"none",fontSize:e.fontSize,fontSizeNormalize:e.fontSizeNormalize,fontWeight:e.fontWeight,fontWidth:e.fontWidth,invertFilter:e.invertFilter,invertGaijiFilter:e.invertGaijiFilter,iOSPatch:e.iOSPatch,iPadOSPatch:e.iPadOSPatch,letterSpacing:e.letterSpacing,ligatures:typeof e.ligatures!="boolean"?null:e.ligatures?"common-ligatures":"none",lineHeight:e.lineHeight,lineLength:t?.effectiveLineLength,linkColor:e.linkColor,noRuby:e.noRuby,paraIndent:e.paragraphIndent,paraSpacing:e.paragraphSpacing,selectionBackgroundColor:e.selectionBackgroundColor,selectionTextColor:e.selectionTextColor,textAlign:e.textAlign,textColor:e.textColor,view:typeof e.scroll!="boolean"?null:e.scroll?"scroll":"paged",visitedColor:e.visitedColor,wordSpacing:e.wordSpacing};this.userProperties=new Pi(o)}updateLayout(e,t,o,n){return this.isCJKVertical?this.computeCJKVerticalLength(e,t):o??this.userProperties.view==="scroll"?this.computeScrollLength(e,t):this.paginate(e,t,n)}getCompensatedMetrics(e,t){let o=e||this.userProperties.fontSize||1,n=o<1?1/o:t?o:1;return{zoomFactor:o,zoomCompensation:n,optimal:Math.round(this.lineLengths.optimalLineLength)*o,minimal:this.lineLengths.minimalLineLength!==null?Math.round(this.lineLengths.minimalLineLength*o):null,maximal:this.lineLengths.maximalLineLength!==null?Math.round(this.lineLengths.maximalLineLength*o):null}}paginate(e,t,o){let n=Math.round(ei(this.containerParent)-this.constraint),r=this.getCompensatedMetrics(e,t),{zoomCompensation:a,optimal:s,minimal:c,maximal:l}=r,h=()=>n>=s&&l!==null?Math.min(Math.round(l*a),n):n,d=1,u=n;if(o===void 0)return{colCount:void 0,effectiveContainerWidth:u,effectiveLineLength:Math.round(u/d*a)};if(o===null)if(n>=s&&l!==null){d=Math.floor(n/s);let m=Math.round(d*(l*a));u=Math.min(m,n)}else u=h();else if(o>1){let m=Math.round(o*(c!==null?c:s));if(n>=m)if(d=o,l===null)u=n;else{let p=Math.round(d*(l*a));u=Math.min(p,n)}else if(c!==null&&n<Math.round(o*c))if(d=Math.floor(n/c),d<=1)d=1,u=h();else{let p=Math.round(d*(s*a));u=Math.min(p,n)}else{d=o;let p=Math.round(d*(s*a));u=Math.min(p,n)}}else d=1,u=h();return{colCount:d,effectiveContainerWidth:u,effectiveLineLength:Math.round(u/d/(e&&e>=1?e:1)*a)}}computeCJKVerticalLength(e,t){let o=Math.round(ei(this.containerParent)-this.constraint),n=Math.round(od(this.containerParent)),r=this.getCompensatedMetrics(e,t),a=r.maximal!==null?Math.min(Math.round(r.maximal*r.zoomCompensation),n):n;return{colCount:void 0,effectiveContainerWidth:o,effectiveLineLength:a}}computeScrollLength(e,t){let o=Math.round(ei(this.containerParent)-this.constraint),n=this.getCompensatedMetrics(e&&(e<1||t)?e:1,t),r=n.zoomCompensation,a=n.optimal,s=n.maximal,c,l=o,h=Math.round(a*r);if(s===null)h=o;else{let d=Math.min(Math.round(s*r),o);h=t?d:Math.round(d*r)}return{colCount:c,effectiveContainerWidth:l,effectiveLineLength:h}}setContainerWidth(){this.container.style.width=`${this.effectiveContainerWidth}px`}resizeHandler(){let e=this.updateLayout(this.userProperties.fontSize,this.userProperties.deprecatedFontSize||this.userProperties.iOSPatch,this.userProperties.view==="scroll",this.cachedColCount);this.userProperties.colCount=e.colCount,this.userProperties.lineLength=e.effectiveLineLength,this.effectiveContainerWidth=e.effectiveContainerWidth,this.container.style.width=`${this.effectiveContainerWidth}px`}};var kg="modulepreload",Cg=function(i){return"/"+i},nd={},Ae=function(i,e,t){let o=Promise.resolve();if(e&&e.length>0){let r=function(c){return Promise.all(c.map(l=>Promise.resolve(l).then(h=>({status:"fulfilled",value:h}),h=>({status:"rejected",reason:h}))))};document.getElementsByTagName("link");let a=document.querySelector("meta[property=csp-nonce]"),s=a?.nonce||a?.getAttribute("nonce");o=r(e.map(c=>{if(c=Cg(c),c in nd)return;nd[c]=!0;let l=c.endsWith(".css"),h=l?'[rel="stylesheet"]':"";if(document.querySelector(`link[href="${c}"]${h}`))return;let d=document.createElement("link");if(d.rel=l?"stylesheet":kg,l||(d.as="script"),d.crossOrigin="",d.href=c,s&&d.setAttribute("nonce",s),document.head.appendChild(d),l)return new Promise((u,m)=>{d.addEventListener("load",u),d.addEventListener("error",()=>m(new Error(`Unable to preload CSS for ${c}`)))})}))}function n(r){let a=new Event("vite:preloadError",{cancelable:!0});if(a.payload=r,window.dispatchEvent(a),!a.defaultPrevented)throw r}return o.then(r=>{for(let a of r||[])a.status==="rejected"&&n(a.reason);return i().catch(n)})};var rd=`// Note: we aren't blocking some of the events right now to try and be as nonintrusive as possible.
// For a more comprehensive implementation, see https://github.com/hackademix/noscript/blob/3a83c0e4a506f175e38b0342dad50cdca3eae836/src/content/syncFetchPolicy.js#L142
// The snippet of code at the beginning of this source is an attempt at defence against JS using persistent storage
(function() {
    const noop = () => {}, emptyObj = {}, emptyPromise = () => Promise.resolve(void 0), fakeStorage = {
        getItem: noop, 
        setItem: noop, 
        removeItem: noop, 
        clear: noop, 
        key: noop, 
        length: 0
    };
    
    ["localStorage", "sessionStorage"].forEach((e) => Object.defineProperty(window, e, {
        get: () => fakeStorage,
        configurable: !0
    }));
    
    Object.defineProperty(document, "cookie", {
        get: () => "",
        set: noop,
        configurable: !0
    });
    
    Object.defineProperty(window, "indexedDB", {
        get: () => {},
        configurable: !0
    });
    
    Object.defineProperty(window, "caches", {
        get: () => emptyObj,
        configurable: !0
    });
    
    Object.defineProperty(navigator, "storage", {
        get: () => ({
            persist: emptyPromise,
            persisted: emptyPromise,
            estimate: () => Promise.resolve({quota: 0, usage: 0})
        }),
        configurable: !0
    });
    
    Object.defineProperty(navigator, "serviceWorker", {
        get: () => ({
            register: emptyPromise,
            getRegistration: emptyPromise,
            ready: emptyPromise()
        }),
        configurable: !0
    });

    window._readium_blockedEvents = [];
    window._readium_blockEvents = true;
    window._readium_eventBlocker = (e) => {
        if(!window._readium_blockEvents) return;
        e.preventDefault();
        e.stopImmediatePropagation();
        _readium_blockedEvents.push([
            1, e, e.currentTarget || e.target
        ]);
    };
    window.addEventListener("DOMContentLoaded", window._readium_eventBlocker, true);
    window.addEventListener("load", window._readium_eventBlocker, true);
})();
`;async function Ld(i,e){let t=i.effectiveLayout===v.fixed,o=e.filter(s=>s.mediaType.isHTML).map(s=>s.href),n=o.length>0?o:[/\.xhtml$/,/\.html$/],r=[{id:"css-selector-generator",as:"script",target:"head",blob:new Blob([dn(Yh)],{type:"text/javascript"})},{id:"execution-prevention",as:"script",target:"head",blob:new Blob([dn(rd)],{type:"text/javascript"}),condition:s=>!!(s.querySelector("script")||s.querySelector("body[onload]:not(body[onload=''])"))}],a=[{id:"onload-proxy",as:"script",target:"head",blob:new Blob([dn(Xh)],{type:"text/javascript"}),condition:s=>!!(s.querySelector("script")||s.querySelector("body[onload]:not(body[onload=''])"))}];if(!t){let s=Rt(i),c,l,h;switch(s){case"rtl":{let[d,u,m]=await Promise.all([Ae(()=>Promise.resolve().then(()=>(sd(),ad)),[]),Ae(()=>Promise.resolve().then(()=>(cd(),ld)),[]),Ae(()=>Promise.resolve().then(()=>(dd(),hd)),[])]);c=d.default,l=u.default,h=m.default;break}case"cjk-horizontal":{let[d,u,m]=await Promise.all([Ae(()=>Promise.resolve().then(()=>(md(),ud)),[]),Ae(()=>Promise.resolve().then(()=>(gd(),pd)),[]),Ae(()=>Promise.resolve().then(()=>(yd(),fd)),[])]);c=d.default,l=u.default,h=m.default;break}case"cjk-vertical":case"mongolian-vertical":{let[d,u,m]=await Promise.all([Ae(()=>Promise.resolve().then(()=>(bd(),Sd)),[]),Ae(()=>Promise.resolve().then(()=>(vd(),_d)),[]),Ae(()=>Promise.resolve().then(()=>(xd(),wd)),[])]);c=d.default,l=u.default,h=m.default;break}default:{let[d,u,m]=await Promise.all([Ae(()=>Promise.resolve().then(()=>(Cd(),kd)),[]),Ae(()=>Promise.resolve().then(()=>(Pd(),Rd)),[]),Ae(()=>Promise.resolve().then(()=>(Td(),Ed)),[])]);c=d.default,l=u.default,h=m.default;break}}if(r.unshift({id:"readium-css-before",as:"link",target:"head",blob:new Blob([so(c)],{type:"text/css"}),rel:"stylesheet"}),a.unshift({id:"readium-css-default",as:"link",target:"head",blob:new Blob([so(l)],{type:"text/css"}),rel:"stylesheet",condition:d=>!(d.querySelector("link[rel='stylesheet']")||d.querySelector("style")||d.querySelector("[style]:not([style=''])"))},{id:"readium-css-after",as:"link",target:"head",blob:new Blob([so(h)],{type:"text/css"}),rel:"stylesheet"}),(s==="cjk-horizontal"||s==="cjk-vertical")&&(i.description==="ebpaj-guide-1.0"||i.otherMetadata?.["ebpaj:guide-version"]!==void 0)){let{default:d}=await Ae(async()=>{let{default:u}=await Promise.resolve().then(()=>(zd(),Fd));return{default:u}},[]);a.push({id:"readium-css-ebpaj",as:"link",target:"head",blob:new Blob([so(d)],{type:"text/css"}),rel:"stylesheet"})}}return[{resources:n,prepend:r,append:a}]}var co=class{constructor(e,t){this.backgroundColor=e.backgroundColor||t.backgroundColor||null,this.blendFilter=typeof e.blendFilter=="boolean"?e.blendFilter:t.blendFilter??null,this.columnCount=e.columnCount!==void 0?e.columnCount:t.columnCount!==void 0?t.columnCount:null,this.constraint=e.constraint||t.constraint,this.darkenFilter=typeof e.darkenFilter=="boolean"?e.darkenFilter:t.darkenFilter??null,this.deprecatedFontSize=typeof e.deprecatedFontSize=="boolean"?e.deprecatedFontSize:t.deprecatedFontSize??null,this.fontFamily=e.fontFamily||t.fontFamily||null,this.fontSize=e.fontSize!==void 0?e.fontSize:t.fontSize!==void 0?t.fontSize:null,this.fontSizeNormalize=typeof e.fontSizeNormalize=="boolean"?e.fontSizeNormalize:t.fontSizeNormalize??null,this.fontOpticalSizing=typeof e.fontOpticalSizing=="boolean"?e.fontOpticalSizing:t.fontOpticalSizing??null,this.fontWeight=e.fontWeight!==void 0?e.fontWeight:t.fontWeight!==void 0?t.fontWeight:null,this.fontWidth=e.fontWidth!==void 0?e.fontWidth:t.fontWidth!==void 0?t.fontWidth:null,this.hyphens=typeof e.hyphens=="boolean"?e.hyphens:t.hyphens??null,this.invertFilter=typeof e.invertFilter=="boolean"?e.invertFilter:t.invertFilter??null,this.invertGaijiFilter=typeof e.invertGaijiFilter=="boolean"?e.invertGaijiFilter:t.invertGaijiFilter??null,this.iOSPatch=this.deprecatedFontSize||e.iOSPatch===!1?!1:e.iOSPatch===!0?(Ve.OS.iOS||Ve.OS.iPadOS)&&Ve.iOSRequest==="mobile":t.iOSPatch,this.iPadOSPatch=this.deprecatedFontSize||e.iPadOSPatch===!1?!1:e.iPadOSPatch===!0?Ve.OS.iPadOS&&Ve.iOSRequest==="desktop":t.iPadOSPatch,this.letterSpacing=e.letterSpacing!==void 0?e.letterSpacing:t.letterSpacing!==void 0?t.letterSpacing:null,this.ligatures=typeof e.ligatures=="boolean"?e.ligatures:t.ligatures??null,this.lineHeight=e.lineHeight!==void 0?e.lineHeight:t.lineHeight!==void 0?t.lineHeight:null,this.linkColor=e.linkColor||t.linkColor||null,this.maximalLineLength=e.maximalLineLength===null?null:e.maximalLineLength||t.maximalLineLength||null,this.minimalLineLength=e.minimalLineLength===null?null:e.minimalLineLength||t.minimalLineLength||null,this.noRuby=typeof e.noRuby=="boolean"?e.noRuby:t.noRuby??null,this.optimalLineLength=e.optimalLineLength||t.optimalLineLength,this.pageGutter=e.pageGutter!==void 0?e.pageGutter:t.pageGutter!==void 0?t.pageGutter:null,this.paragraphIndent=e.paragraphIndent!==void 0?e.paragraphIndent:t.paragraphIndent!==void 0?t.paragraphIndent:null,this.paragraphSpacing=e.paragraphSpacing!==void 0?e.paragraphSpacing:t.paragraphSpacing!==void 0?t.paragraphSpacing:null,this.scroll=typeof e.scroll=="boolean"?e.scroll:t.scroll??null,this.scrollPaddingTop=e.scrollPaddingTop!==void 0?e.scrollPaddingTop:t.scrollPaddingTop!==void 0?t.scrollPaddingTop:null,this.scrollPaddingBottom=e.scrollPaddingBottom!==void 0?e.scrollPaddingBottom:t.scrollPaddingBottom!==void 0?t.scrollPaddingBottom:null,this.scrollPaddingLeft=e.scrollPaddingLeft!==void 0?e.scrollPaddingLeft:t.scrollPaddingLeft!==void 0?t.scrollPaddingLeft:null,this.scrollPaddingRight=e.scrollPaddingRight!==void 0?e.scrollPaddingRight:t.scrollPaddingRight!==void 0?t.scrollPaddingRight:null,this.selectionBackgroundColor=e.selectionBackgroundColor||t.selectionBackgroundColor||null,this.selectionTextColor=e.selectionTextColor||t.selectionTextColor||null,this.textAlign=e.textAlign||t.textAlign||null,this.textColor=e.textColor||t.textColor||null,this.textNormalization=typeof e.textNormalization=="boolean"?e.textNormalization:t.textNormalization??null,this.visitedColor=e.visitedColor||t.visitedColor||null,this.wordSpacing=e.wordSpacing!==void 0?e.wordSpacing:t.wordSpacing!==void 0?t.wordSpacing:null,this.experiments=t.experiments||null}};var Dg="'Iowan Old Style', Sitka, 'Sitka Text', Palatino, 'Book Antiqua', 'URW Palladio L', P052, serif",Od={oldStyleTf:Dg};var Hg=16,Ad=Od.oldStyleTf,On=class i{constructor(e){this._optimalLineLength=null,this._canvas=document.createElement("canvas"),this._optimalChars=e.optimalChars,this._minChars=e.minChars,this._maxChars=e.maxChars,this._baseFontSize=e.baseFontSize||Hg,this._fontFace=e.fontFace||Ad,this._sample=e.sample||null,this._padding=e.padding??0,this._letterSpacing=e.letterSpacing?Math.round(e.letterSpacing*this._baseFontSize):0,this._wordSpacing=e.wordSpacing?Math.round(e.wordSpacing*this._baseFontSize):0,this._isCJK=e.isCJK||!1,this._getRelative=e.getRelative||!1,this._minDivider=this._minChars&&this._minChars<this._optimalChars?this._optimalChars/this._minChars:this._minChars===null?null:1,this._maxMultiplier=this._maxChars&&this._maxChars>this._optimalChars?this._maxChars/this._optimalChars:this._maxChars===null?null:1,this._approximatedWordSpaces=i.approximateWordSpaces(this._optimalChars,this._sample)}updateMultipliers(){this._minDivider=this._minChars&&this._minChars<this._optimalChars?this._optimalChars/this._minChars:this._minChars===null?null:1,this._maxMultiplier=this._maxChars&&this._maxChars>this._optimalChars?this._maxChars/this._optimalChars:this._maxChars===null?null:1}update(e){e.optimalChars&&(this._optimalChars=e.optimalChars),e.minChars!==void 0&&(this._minChars=e.minChars),e.maxChars!==void 0&&(this._maxChars=e.maxChars),e.baseFontSize&&(this._baseFontSize=e.baseFontSize),e.fontFace!==void 0&&(this._fontFace=e.fontFace||Ad),e.letterSpacing&&(this._letterSpacing=e.letterSpacing),e.wordSpacing&&(this._wordSpacing=e.wordSpacing),e.isCJK!=null&&(this._isCJK=e.isCJK),e.padding!==void 0&&(this._padding=e.padding??0),e.getRelative&&(this._getRelative=e.getRelative),e.sample&&(this._sample=e.sample,this._approximatedWordSpaces=i.approximateWordSpaces(this._optimalChars,this._sample)),this.updateMultipliers(),this._optimalLineLength=this.getOptimalLineLength()}get baseFontSize(){return this._baseFontSize}get minimalLineLength(){return this._optimalLineLength||(this._optimalLineLength=this.getOptimalLineLength()),this._minDivider!==null?Math.round(this._optimalLineLength/this._minDivider+this._padding)/(this._getRelative?this._baseFontSize:1):null}get maximalLineLength(){return this._optimalLineLength||(this._optimalLineLength=this.getOptimalLineLength()),this._maxMultiplier!==null?Math.round(this._optimalLineLength*this._maxMultiplier+this._padding)/(this._getRelative?this._baseFontSize:1):null}get optimalLineLength(){return this._optimalLineLength||(this._optimalLineLength=this.getOptimalLineLength()),Math.round(this._optimalLineLength+this._padding)/(this._getRelative?this._baseFontSize:1)}get all(){return this._optimalLineLength||(this._optimalLineLength=this.getOptimalLineLength()),{min:this.minimalLineLength,max:this.maximalLineLength,optimal:this.optimalLineLength,baseFontSize:this._baseFontSize}}static approximateWordSpaces(e,t){let o=0;if(t&&t.length>=e){let n=t.match(/([\s]+)/gi);o=(n?n.length:0)*(e/t.length)}return o}getLineLengthFallback(){let e=this._letterSpacing*(this._optimalChars-1),t=this._wordSpacing*this._approximatedWordSpaces;return this._optimalChars*(this._baseFontSize*.5)+e+t}getOptimalLineLength(){if(this._fontFace){if(typeof this._fontFace=="string")return this.measureText(this._fontFace);{let e=new FontFace(this._fontFace.name,`url(${this._fontFace.url})`);e.load().then(()=>(document.fonts.add(e),this.measureText(e.family)),t=>{})}}return this.getLineLengthFallback()}measureText(e){let t=this._canvas.getContext("2d");if(t&&e){let o=this._isCJK?"\u6C34".repeat(this._optimalChars):"0".repeat(this._optimalChars);if(t.font=`${this._baseFontSize}px ${e}`,this._sample&&this._sample.length>=this._optimalChars&&(o=this._sample.slice(0,this._optimalChars)),Object.hasOwn(t,"letterSpacing")&&Object.hasOwn(t,"wordSpacing"))return t.letterSpacing=this._letterSpacing.toString()+"px",t.wordSpacing=this._wordSpacing.toString()+"px",t.measureText(o).width;{let n=this._letterSpacing*(this._optimalChars-1),r=this._wordSpacing*i.approximateWordSpaces(this._optimalChars,this._sample);return t.measureText(o).width+n+r}}else return this.getLineLengthFallback()}};var Wg=i=>({frameLoaded:i.frameLoaded||(()=>{}),positionChanged:i.positionChanged||(()=>{}),timelineItemChanged:i.timelineItemChanged||(()=>{}),tap:i.tap||(()=>!1),click:i.click||(()=>!1),zoom:i.zoom||(()=>{}),miscPointer:i.miscPointer||(()=>{}),scroll:i.scroll||(()=>{}),customEvent:i.customEvent||(()=>{}),handleLocator:i.handleLocator||(()=>!1),textSelected:i.textSelected||(()=>{}),contentProtection:i.contentProtection||(()=>{}),contextMenu:i.contextMenu||(()=>{}),peripheral:i.peripheral||(()=>{})});function Bg(i,e){return i.length===e.length&&i.every((t,o)=>t===e[o])}var An=class i extends nn{constructor(e,t,o,n=[],r=void 0,a={preferences:{},defaults:{}}){super(),this._visibleFragmentIds=[],this._notifiedVisibleFragmentIds=[],this._timelineAugmented=!1,this._preferencesEditor=null,this._injector=null,this._isNavigating=!1,this._navigatorProtector=null,this._keyboardPeripheralsManager=null,this._suspiciousActivityListener=null,this._keyboardPeripheralListener=null,this._decorations=new Map,this._decorationObservers=new Map,this._decorationHoveredDecorations=new Map,this._decorationActivationState=new Map,this._decorationHoverState=new Map,this._decorationActivationConsumed=!1,this.reflowViewport={readingOrder:[],progressions:new Map,positions:null},this.pub=t,this.container=e,this.listeners=Wg(o),this.currentLocation=r,n.length&&(this.positions=n),this._preferences=new Zt(a.preferences),this._defaults=new Fn(a.defaults),this._settings=new co(this._preferences,this._defaults);let s=Rt(t.metadata),c=s==="cjk-horizontal",l=s==="cjk-vertical",h=l||s==="mongolian-vertical",d=c||l;this._css=new Ln({rsProperties:new zn({noVerticalPagination:h||void 0}),userProperties:new Pi({}),lineLengths:new On({optimalChars:this._settings.optimalLineLength,minChars:this._settings.minimalLineLength,maxChars:this._settings.maximalLineLength,padding:this._settings.scroll?(this._settings.scrollPaddingLeft||0)+(this._settings.scrollPaddingRight||0):(this._settings.pageGutter||0)*2,fontFace:this._settings.fontFamily,letterSpacing:this._settings.letterSpacing,wordSpacing:this._settings.wordSpacing,isCJK:d}),container:e,constraint:this._settings.constraint,isCJKVertical:h}),this._layout=i.determineLayout(t,!!this._settings.scroll),this.currentProgression=t.metadata.effectiveReadingProgression,this._injectablesConfig=a.injectables||{rules:[],allowedDomains:[]},this._readiumRulesPromise=Ld(t.metadata,t.readingOrder.items),this._contentProtection=a.contentProtection||{},this._decoratorConfig=a.decoratorConfig||{},this._keyboardPeripherals=this.mergeKeyboardPeripherals(this._contentProtection,a.keyboardPeripherals||[]),(this._contentProtection.disableContextMenu||this._contentProtection.checkAutomation||this._contentProtection.checkIFrameEmbedding||this._contentProtection.monitorDevTools||this._contentProtection.protectPrinting?.disable)&&(this._navigatorProtector=new yn(this._contentProtection),this._suspiciousActivityListener=u=>{let{type:m,...p}=u.detail;m==="context_menu"?this.listeners.contextMenu(p):this.listeners.contentProtection(m,p)},window.addEventListener(Sn,this._suspiciousActivityListener)),this._keyboardPeripherals.length>0&&(this._keyboardPeripheralsManager=new bn({keyboardPeripherals:this._keyboardPeripherals}),this._keyboardPeripheralListener=u=>{let m=u.detail;this.listeners.peripheral(m)},window.addEventListener(_n,this._keyboardPeripheralListener)),this.resizeObserver=new ResizeObserver(()=>this.ownerWindow.requestAnimationFrame(async()=>await this.resizeHandler())),this.resizeObserver.observe(this.container.parentElement||document.documentElement)}static determineLayout(e,t){let o=e.metadata.effectiveLayout;if(o===v.fixed)return v.fixed;if(e.metadata.otherMetadata&&"http://openmangaformat.org/schema/1.0#version"in e.metadata.otherMetadata)return v.fixed;if(e.metadata?.conformsTo?.includes(Ee.DIVINA))return v.fixed;if(o===v.scrolled)return v.scrolled;let n=Rt(e.metadata);return n==="cjk-vertical"||n==="mongolian-vertical"?v.scrolled:o===v.reflowable&&t?v.scrolled:v.reflowable}async load(){if(this.positions?.length||(this.positions=await this.pub.positionsFromManifest()),!this._injector){let e=await this._readiumRulesPromise;this._injector=new hn({rules:[...e,...this._injectablesConfig.rules],allowedDomains:this._injectablesConfig.allowedDomains})}if(this._layout===v.fixed)this.framePool=new Tn(this.container,this.positions,this.pub,this._injector,this._contentProtection,this._keyboardPeripherals),this.framePool.listener=(e,t)=>{this.eventListener(e,t)};else{await this.updateCSS(!1);let e=this.compileCSSProperties(this._css);this.framePool=new vn(this.container,this.positions,e,this._injector,this._contentProtection,this._keyboardPeripherals,t=>this.pub.timeline.segmentsForHref(t).flatMap(o=>o.references).map(o=>{let n=o.indexOf("#");return n>=0?o.slice(n+1):""}).filter(Boolean))}this.currentLocation===void 0&&(this.currentLocation=this.positions[0]),await this.resizeHandler(),await this.apply()}get settings(){if(this._layout===v.fixed)return Object.freeze({...this._settings});{let e=this._css.userProperties.colCount||this._css.rsProperties.colCount||this._settings.columnCount;return Object.freeze({...this._settings,columnCount:e})}}get preferencesEditor(){return this._preferencesEditor===null&&(this._preferencesEditor=new lo(this._preferences,this.settings,this.pub.metadata)),this._preferencesEditor}async submitPreferences(e){this._preferences=this._preferences.merging(e),await this.applyPreferences()}async applyPreferences(){let e=this._settings;this._settings=new co(this._preferences,this._defaults),this._preferencesEditor!==null&&(this._preferencesEditor=new lo(this._preferences,this.settings,this.pub.metadata)),this._layout===v.fixed?this.handleFXLPrefs(e,this._settings):await this.updateCSS(!0)}handleFXLPrefs(e,t){e.columnCount!==t.columnCount&&this.framePool.setPerPage(t.columnCount)}async updateCSS(e){this._css.update(this._settings),e&&await this.commitCSS(this._css)}compileCSSProperties(e){let t={};for(let[o,n]of Object.entries(e.rsProperties.toCSSProperties()))t[o]=n;for(let[o,n]of Object.entries(e.userProperties.toCSSProperties()))t[o]=n;return t}async commitCSS(e){if(!this.framePool)return;let t=this.compileCSSProperties(e);this.framePool.setCSSProperties(t),this._css.userProperties.view==="paged"&&this._layout===v.scrolled?await this.setLayout(v.reflowable):this._css.userProperties.view==="scroll"&&this._layout===v.reflowable&&await this.setLayout(v.scrolled),this._css.setContainerWidth()}async resizeHandler(){let e=this.container.parentElement||document.documentElement;if(this._layout===v.fixed){if(this.container.style.width=`${ei(e)-this._settings.constraint}px`,!this.framePool)return;this.framePool.resizeHandler()}else{let t=this._css.userProperties.colCount,o=this._css.userProperties.lineLength;this._css.resizeHandler(),(this._css.userProperties.view!=="scroll"&&t!==this._css.userProperties.colCount||o!==this._css.userProperties.lineLength)&&await this.commitCSS(this._css)}}get layout(){return this._layout}get ownerWindow(){return this.container.ownerDocument.defaultView||window}get _cframes(){return(this.framePool?.currentFrames??[]).filter(e=>!(e instanceof Jt&&e.isDestroyed))}get pool(){return this.framePool}eventListener(e,t,o){switch(e){case"_pong":if(this.listeners.frameLoaded(this._cframes[0].iframe.contentWindow),this.listeners.positionChanged(this.currentLocation),this._notifyTimelineChange(this.currentLocation),o){let l=this._cframes.filter(d=>!!d).indexOf(o),h=l>=0?this.viewport.readingOrder[l]:void 0;h&&this._reapplyDecorationsToFrame(o,h)}else this._reapplyDecorationsToCurrentFrames();break;case"first_visible_locator":let n=B.deserialize(t);if(!n)break;this.currentLocation=new B({href:this.currentLocation.href,type:this.currentLocation.type,title:this.currentLocation.title,locations:n?.locations,text:n?.text}),this.listeners.positionChanged(this.currentLocation),this._notifyTimelineChange(this.currentLocation);break;case"text_selected":{let l=t;if(o){let h=this._cframes.filter(u=>!!u).indexOf(o),d=h>=0?this.viewport.readingOrder[h]:void 0;if(d){let u=this.pub.readingOrder.findWithHref(d);l.locator=new B({href:d,type:u.type||"application/xhtml+xml",text:new ge({highlight:l.text})})}}this.listeners.textSelected(l);break}case"decoration_activated":{this._handleDecorationActivated(t)&&(this._decorationActivationConsumed=!0);break}case"decoration_pointer_enter":this._handleDecorationPointerEnter(t);break;case"decoration_pointer_leave":this._handleDecorationPointerLeave(t);break;case"click":case"tap":if(this._decorationActivationConsumed){this._decorationActivationConsumed=!1;break}let r=t;if(r.interactiveElement){let l=new DOMParser().parseFromString(r.interactiveElement,"text/html").body.children[0];if(l.nodeType===l.ELEMENT_NODE&&l.nodeName==="A"&&l.hasAttribute("href")){let h=l.attributes.getNamedItem("href")?.value;if(h.startsWith("#"))this.go(this.currentLocation.copyWithLocations({fragments:[h.substring(1)]}),!1,()=>{});else if(h.startsWith("http://")||h.startsWith("https://")||h.startsWith("mailto:")||h.startsWith("tel:"))this.listeners.handleLocator(new De({href:h}).locator);else try{this.goLink(new De({href:aa.join(aa.dirname(this.currentLocation.href),h)}),!1,()=>{})}catch(d){console.warn(`Couldn't go to link for ${h}: ${d}`),this.listeners.handleLocator(new De({href:h}).locator)}}else console.log("Clicked on",l)}else{if(this._layout===v.fixed&&this.framePool.doNotDisturb&&(r.doNotDisturb=!0),this._layout===v.fixed&&(this.currentProgression===O.rtl||this.currentProgression===O.ltr)&&this.framePool.currentFrames.length>1){let h=this.framePool.currentFrames;r.targetFrameSrc===h[this.currentProgression===O.rtl?0:1]?.source&&(r.x+=(h[this.currentProgression===O.rtl?1:0]?.iframe.contentWindow?.innerWidth??0)*window.devicePixelRatio)}if(e==="click"?this.listeners.click(r):this.listeners.tap(r))break;let l=(this._cframes.length===2?this._cframes[0].window.innerWidth+this._cframes[1].window.innerWidth:this._cframes[0].window.innerWidth)*window.devicePixelRatio/4;r.x>=l&&r.x<=l*3&&this.listeners.miscPointer(1),r.x<l?this.goLeft(!1,()=>{}):r.x>l*3&&this.goRight(!1,()=>{})}break;case"tap_more":this.listeners.miscPointer(t);break;case"no_more":this.changeResource(1);break;case"no_less":this.changeResource(-1);break;case"swipe":break;case"scroll":this.listeners.scroll(t);break;case"zoom":this.listeners.zoom(t);break;case"progress":this.syncLocation(t);break;case"content_protection":let a=t;this.listeners.contentProtection(a.type,a);break;case"context_menu":this.listeners.contextMenu(t);break;case"keyboard_peripherals":let s=t,c={...s,interactiveElement:void 0};s.interactiveElement&&(c.interactiveElement=new DOMParser().parseFromString(s.interactiveElement,"text/html").body.children[0]),this.listeners.peripheral(c);break;case"log":console.log(this._cframes[0]?.source?.split("/")[3],...t);break;default:this.listeners.customEvent(e,t);break}}determineModules(){let e=Array.from(ki.keys());if(this._layout===v.fixed)return e.filter(n=>qr.includes(n));e=e.filter(n=>$r.includes(n));let t=Rt(this.pub.metadata);if(t==="cjk-vertical"||t==="mongolian-vertical")return e.filter(n=>n!=="column_snapper"&&n!=="scroll_snapper");let o=e;return this._layout===v.scrolled?e=o.filter(n=>n!=="column_snapper"&&n!=="cjk_vertical_snapper"):e=o.filter(n=>n!=="scroll_snapper"&&n!=="cjk_vertical_snapper"),e}attachListener(){let e=this._cframes.filter(t=>!!t);if(e.length===0)throw Error("no cframe to attach listener to");e.forEach(t=>{t.msg&&(t.msg.listener=(o,n)=>{this.eventListener(o,n,t)})}),this._reapplyDecorationsToCurrentFrames()}async apply(){if(await this.framePool.update(this.pub,this.currentLocator,this.determineModules()),this.attachListener(),this.pub.readingOrder.findIndexWithHref(this.currentLocation.href)<0)throw Error("Link for "+this.currentLocation.href+" not found!")}supportsDecorationStyle(e){return ia(e,this._decoratorConfig.decorationTemplates)}registerDecorationObserver(e,t){this._decorationObservers.has(e)||this._decorationObservers.set(e,new Set),this._decorationObservers.get(e).add(t),t.onDecorationActivated&&(this._decorationActivationState.set(e,!0),this._sendDecorationActivationToFrames(e,!0)),(t.onDecorationPointerEnter||t.onDecorationPointerLeave)&&(this._decorationHoverState.set(e,!0),this._sendDecorationHoverToFrames(e,!0))}unregisterDecorationObserver(e){this._decorationObservers.forEach((t,o)=>{if(!t.has(e))return;t.delete(e);let n=[...t].some(a=>a.onDecorationActivated);this._decorationActivationState.has(o)&&!n&&(this._decorationActivationState.delete(o),this._sendDecorationActivationToFrames(o,!1));let r=[...t].some(a=>a.onDecorationPointerEnter||a.onDecorationPointerLeave);this._decorationHoverState.has(o)&&!r&&(this._decorationHoverState.delete(o),this._sendDecorationHoverToFrames(o,!1))})}_sendDecorationActivationToFrames(e,t){this._cframes.filter(o=>!!o).forEach(o=>{o.msg&&o.msg.send("decoration_activatable",{group:e,activatable:t})})}_sendDecorationHoverToFrames(e,t){this._cframes.filter(o=>!!o).forEach(o=>{o.msg&&o.msg.send("decoration_hoverable",{group:e,hoverable:t})})}applyDecorations(e,t){let o=this._decorations.get(t)??[],n=new Map(o.map(d=>[d.id,d])),r=new Map(e.map(d=>[d.id,d])),a=[],s=[],c=[];for(let[d,u]of n)r.has(d)?oa(u,r.get(d))||c.push(r.get(d)):a.push(d);for(let[d,u]of r)n.has(d)||s.push(u);this._decorations.set(t,e),this._sendDecorationOps(t,a,s,c,o);let l=this._decorationActivationState.get(t);l!==void 0&&this._sendDecorationActivationToFrames(t,l);let h=this._decorationHoverState.get(t);h!==void 0&&this._sendDecorationHoverToFrames(t,h)}_sendDecorationOps(e,t,o,n,r){let a=this._cframes.filter(l=>!!l),s=new Map(r.map(l=>[l.id,l])),c=this.viewport.readingOrder;a.forEach((l,h)=>{if(!l.msg)return;let d=c[h];if(d){for(let u of t){let m=s.get(u);!m||m.locator.href!==d||l.msg.send("decorate",{group:e,action:"remove",decoration:{id:u}})}for(let u of o)u.locator.href===d&&l.msg.send("decorate",{group:e,action:"add",decoration:ro(u,this._decoratorConfig.decorationTemplates)});for(let u of n)u.locator.href===d&&l.msg.send("decorate",{group:e,action:"update",decoration:ro(u,this._decoratorConfig.decorationTemplates)})}})}_reapplyDecorationsToFrame(e,t){if(e.msg){for(let[o,n]of this._decorations){let r=n.filter(a=>a.locator.href===t);if(r.length!==0){e.msg.send("decorate",{group:o,action:"clear"});for(let a of r)e.msg.send("decorate",{group:o,action:"add",decoration:ro(a,this._decoratorConfig.decorationTemplates)})}}for(let[o,n]of this._decorationActivationState)e.msg.send("decoration_activatable",{group:o,activatable:n});for(let[o,n]of this._decorationHoverState)e.msg.send("decoration_hoverable",{group:o,hoverable:n})}}_reapplyDecorationsToCurrentFrames(){let e=this._cframes.filter(o=>!!o),t=this.viewport.readingOrder;e.forEach((o,n)=>{let r=t[n];r&&this._reapplyDecorationsToFrame(o,r)})}_handleDecorationActivated(e){let t=this._decorationObservers.get(e.group);if(!t||t.size===0)return!1;let o=(this._decorations.get(e.group)??[]).find(a=>a.id===e.decorationId);if(!o)return!1;let n={decoration:o,group:e.group,rect:e.rect,point:e.point},r=!1;for(let a of t)a.onDecorationActivated?.(n)&&(r=!0);return r}_handleDecorationPointerEnter(e){let t=this._decorationObservers.get(e.group);if(!t||t.size===0)return;let o=(this._decorations.get(e.group)??[]).find(r=>r.id===e.decorationId);if(!o)return;this._decorationHoveredDecorations.set(e.group,o);let n={decoration:o,group:e.group,rect:e.rect,point:e.point};for(let r of t)r.onDecorationPointerEnter?.(n)}_handleDecorationPointerLeave(e){let t=this._decorationObservers.get(e.group);if(!t||t.size===0)return;let o=(this._decorations.get(e.group)??[]).find(r=>r.id===e.decorationId)??this._decorationHoveredDecorations.get(e.group);if(this._decorationHoveredDecorations.delete(e.group),!o)return;let n={decoration:o,group:e.group,rect:e.rect,point:e.point};for(let r of t)r.onDecorationPointerLeave?.(n)}async destroy(){this._suspiciousActivityListener&&window.removeEventListener(Sn,this._suspiciousActivityListener),this._keyboardPeripheralListener&&window.removeEventListener(_n,this._keyboardPeripheralListener),this._navigatorProtector?.destroy(),this._keyboardPeripheralsManager?.destroy(),await this.framePool?.destroy(),this._decorations.clear(),this._decorationObservers.clear(),this._decorationHoveredDecorations.clear(),this._decorationActivationState.clear(),this._decorationHoverState.clear()}async changeResource(e){if(e===0)return!1;if(this._layout===v.fixed){let n=this.framePool,r=n.viewport.positions[0];if(e===1){if(!n.next(n.perPage))return!1}else if(e===-1){if(!n.prev(n.perPage))return!1}else throw Error("Invalid relative value for FXL");let a=n.viewport.positions[0];if(r>a){for(let s=this.positions.length-1;s>=0;s--)if(this.positions[s].href===this.pub.readingOrder.items[a-1].href){this.currentLocation=this.positions[s].copyWithLocations({progression:.999999999999});break}}else if(r<a){for(let s=0;s<this.positions.length;s++)if(this.positions[s].href===this.pub.readingOrder.items[a-1].href){this.currentLocation=this.positions[s];break}}return await this.apply(),this.listeners.positionChanged(this.currentLocation),this._notifyTimelineChange(this.currentLocation),!0}let t=this.pub.readingOrder.findIndexWithHref(this.currentLocation.href),o=Math.max(0,Math.min(this.pub.readingOrder.items.length-1,t+e));if(o===t)return this._cframes[0]?.msg?.send("shake",void 0,async n=>{}),!1;if(t>o){for(let n=this.positions.length-1;n>=0;n--)if(this.positions[n].href===this.pub.readingOrder.items[o].href){this.currentLocation=this.positions[n].copyWithLocations({progression:.999999999999});break}}else for(let n=0;n<this.positions.length;n++)if(this.positions[n].href===this.pub.readingOrder.items[o].href){this.currentLocation=this.positions[n];break}return await this.apply(),!0}findLastPositionInProgressionRange(e,t){let o=e.findLastIndex(n=>{let r=n.locations.progression;return!!(r&&r>t.start&&r<=t.end)});return o!==-1?e[o]:void 0}findNearestPositions(e){let t=this.positions.filter(a=>a.href===this.currentLocation.href),o=this.currentLocation,n,r=t.findLastIndex(a=>(a.locations.progression??0)<=e.start);if(r!==-1){o=t[r];let a=t.slice(r+1);n=this.findLastPositionInProgressionRange(a,e)}return{first:o,last:n}}updateViewport(e){this.reflowViewport.readingOrder=[],this.reflowViewport.progressions.clear(),this.reflowViewport.positions=null,this.currentLocation&&(this.reflowViewport.readingOrder.push(this.currentLocation.href),this.reflowViewport.progressions.set(this.currentLocation.href,e),this.currentLocation.locations?.position!==void 0&&(this.reflowViewport.positions=[this.currentLocation.locations.position],this.lastLocationInView?.locations?.position!==void 0&&this.reflowViewport.positions.push(this.lastLocationInView.locations.position)))}async syncLocation(e){let t=e,o=this.findNearestPositions(t);this.currentLocation=o.first.copyWithLocations({progression:t.start}),this.lastLocationInView=o.last,this.updateViewport(t),this.listeners.positionChanged(this.currentLocation);let n=t.fragmentId?this.currentLocation.copyWithLocations({fragments:[`#${t.fragmentId}`]}):this.currentLocation;this._visibleFragmentIds=t.visibleFragmentIds??[],this._notifyTimelineChange(n),await this.framePool.update(this.pub,this.currentLocation,this.determineModules())}goBackward(e,t){if(this._isNavigating){t(!1);return}this._isNavigating=!0,this._layout===v.fixed?this.changeResource(-1).then(o=>{this._isNavigating=!1,t(o)}):this._cframes[0]?.msg?.send("go_prev",void 0,async o=>{if(o)this._isNavigating=!1,t(!0);else{let n=await this.changeResource(-1);this._isNavigating=!1,t(n)}})}goForward(e,t){if(this._isNavigating){t(!1);return}this._isNavigating=!0,this._layout===v.fixed?this.changeResource(1).then(o=>{this._isNavigating=!1,t(o)}):this._cframes[0]?.msg?.send("go_next",void 0,async o=>{if(o)this._isNavigating=!1,t(!0);else{let n=await this.changeResource(1);this._isNavigating=!1,t(n)}})}get currentLocator(){return this.currentLocation}get viewport(){return this._layout===v.fixed?this.framePool?this.framePool.viewport:{readingOrder:[],progressions:new Map,positions:null}:this.reflowViewport}get isScrollStart(){let e=this.viewport.readingOrder[0];return this.viewport.progressions.get(e)?.start===0}get isScrollEnd(){let e=this.viewport.readingOrder[this.viewport.readingOrder.length-1];return this.viewport.progressions.get(e)?.end===1}get canGoBackward(){let e=this.pub.readingOrder.items[0]?.href;return!(this.viewport.progressions.has(e)&&this.viewport.progressions.get(e)?.start===0)}get canGoForward(){let e=this.pub.readingOrder.items[this.pub.readingOrder.items.length-1]?.href;return!(this.viewport.progressions.has(e)&&this.viewport.progressions.get(e)?.end===1)}get readingProgression(){return this.currentProgression}async setLayout(e){this._layout!==e&&(this._layout=e,await this.framePool.update(this.pub,this.currentLocator,this.determineModules(),!0),this.attachListener())}get publication(){return this.pub}get timeline(){let e=this.pub.timeline;if(!this._timelineAugmented&&this.positions?.length){let t=this.positions,o=new Set;e.augment((n,r)=>{if(n.children?.length)return{};let a=r.href.indexOf("#"),s=a>=0?r.href.slice(0,a):r.href,c=a>=0?r.href.slice(a+1):void 0,l=t.filter(u=>u.href===s);if(!l.length)return{};let h=c?l.find(u=>u.locations.fragments[0]===c):void 0,d;return h?d=h:o.has(s)?d=void 0:(o.add(s),d=l.reduce((u,m)=>(m.locations.position??1/0)<(u.locations.position??1/0)?m:u)),d?{position:d.locations.position,scroll:h?.locations.progression}:{}}),this._timelineAugmented=!0}return this._wrappedTimeline||(this._wrappedTimeline=new Proxy(e,{get:(t,o)=>{if(o!=="navigableFrom"){let n=Reflect.get(t,o,t);return typeof n=="function"?n.bind(t):n}return n=>{let r=this._visibleFragmentIds,a=(r.length?t.locate(this.currentLocation.copyWithLocations({fragments:[`#${r[0]}`]})):void 0)??n,s=(r.length?t.locate(this.currentLocation.copyWithLocations({fragments:[`#${r[r.length-1]}`]})):void 0)??n;if(this.isScrollStart){let h=t.ancestors(a).find(d=>d.references.includes(this.currentLocation.href));h&&(a=h)}let c=t.navigableFrom(a).previous,l=t.navigableFrom(s).next;return{previous:c,next:l}}}})),this._wrappedTimeline}async loadLocator(e,t){let o=!1,n=bt(e.locations);if(e.text?.highlight?o=await new Promise((s,c)=>{this._cframes[0].msg.send("go_text",n?[e.text?.serialize(),n]:e.text?.serialize(),l=>s(l))}):n&&(o=await new Promise((s,c)=>{this._cframes[0].msg.send("go_text",["",n],l=>s(l))})),o){t(o);return}let r=qi(e.locations);if(r&&(o=await new Promise((s,c)=>{this._cframes[0].msg.send("go_id",r,l=>s(l))})),o){t(o);return}let a=e?.locations?.progression;a===0||a&&a>0?o=await new Promise((s,c)=>{this._cframes[0].msg.send("go_progression",a,l=>s(l))}):o=!0,t(o)}go(e,t,o){let n=e.href.split("#")[0],r=this.pub.readingOrder.findWithHref(n);if(!r)return o(this.listeners.handleLocator(e));if(this._isNavigating){o(!1);return}this._isNavigating=!0;let a=this.currentLocation,s=!1,c=l=>{s||(s=!0,this._isNavigating=!1,o(l))};this.currentLocation=this.positions.find(l=>l.href===r.href),this.apply().then(()=>this.loadLocator(e,c)).then(()=>{this.attachListener()}).catch(()=>{s||(this.currentLocation=a,c(!1))})}goLink(e,t,o){return this.go(e.locator,t,o)}_notifyTimelineChange(e){let t=this.timeline.locate(e),o=!Bg(this._visibleFragmentIds,this._notifiedVisibleFragmentIds);(t!==this._currentTimelineItem||o)&&(this._currentTimelineItem=t,this._notifiedVisibleFragmentIds=this._visibleFragmentIds,this.listeners.timelineItemChanged(t))}};var rp={};_(rp,{Lexer:()=>ai,List:()=>pe,OffsetToLocation:()=>Ai,TokenStream:()=>Mi,clone:()=>br,createLexer:()=>mw,createSyntax:()=>dr,definitionSyntax:()=>ts,find:()=>gw,findAll:()=>yw,findLast:()=>fw,fork:()=>_w,fromPlainObject:()=>bw,generate:()=>dw,ident:()=>Sc,isCustomProperty:()=>vo,keyword:()=>_o,lexer:()=>uw,parse:()=>hw,property:()=>Qn,string:()=>gr,toPlainObject:()=>Sw,tokenNames:()=>Ft,tokenTypes:()=>Mn,tokenize:()=>cw,url:()=>yr,vendorPrefix:()=>Of,version:()=>aw,walk:()=>pw});var Mn={};_(Mn,{AtKeyword:()=>Z,BadString:()=>Ei,BadUrl:()=>ye,CDC:()=>Se,CDO:()=>ti,Colon:()=>ce,Comma:()=>be,Comment:()=>ee,Delim:()=>z,Dimension:()=>F,EOF:()=>dt,Function:()=>E,Hash:()=>I,Ident:()=>S,LeftCurlyBracket:()=>ae,LeftParenthesis:()=>A,LeftSquareBracket:()=>ke,Number:()=>R,Percentage:()=>j,RightCurlyBracket:()=>Ce,RightParenthesis:()=>P,RightSquareBracket:()=>Me,Semicolon:()=>he,String:()=>He,Url:()=>se,WhiteSpace:()=>U});var dt=0,S=1,E=2,Z=3,I=4,He=5,Ei=6,se=7,ye=8,z=9,R=10,j=11,F=12,U=13,ti=14,Se=15,ce=16,he=17,be=18,ke=19,Me=20,A=21,P=22,ae=23,Ce=24,ee=25;function te(i){return i>=48&&i<=57}function Ne(i){return te(i)||i>=65&&i<=70||i>=97&&i<=102}function In(i){return i>=65&&i<=90}function jg(i){return i>=97&&i<=122}function Gg(i){return In(i)||jg(i)}function Vg(i){return i>=128}function Nn(i){return Gg(i)||Vg(i)||i===95}function Ti(i){return Nn(i)||te(i)||i===45}function Kg(i){return i>=0&&i<=8||i===11||i>=14&&i<=31||i===127}function ho(i){return i===10||i===13||i===12}function nt(i){return ho(i)||i===32||i===9}function _e(i,e){return!(i!==92||ho(e)||e===0)}function Fi(i,e,t){return i===45?Nn(e)||e===45||_e(e,t):Nn(i)?!0:i===92?_e(i,e):!1}function Un(i,e,t){return i===43||i===45?te(e)?2:e===46&&te(t)?3:0:i===46?te(e)?2:0:te(i)?1:0}function Dn(i){return i===65279||i===65534?1:0}var Sa=new Array(128),Yg=128,uo=130,ba=131,Hn=132,_a=133;for(let i=0;i<Sa.length;i++)Sa[i]=nt(i)&&uo||te(i)&&ba||Nn(i)&&Hn||Kg(i)&&_a||i||Yg;function Wn(i){return i<128?Sa[i]:Hn}function zi(i,e){return e<i.length?i.charCodeAt(e):0}function Bn(i,e,t){return t===13&&zi(i,e+1)===10?2:1}function ut(i,e,t){let o=i.charCodeAt(e);return In(o)&&(o=o|32),o===t}function mt(i,e,t,o){if(t-e!==o.length||e<0||t>i.length)return!1;for(let n=e;n<t;n++){let r=o.charCodeAt(n-e),a=i.charCodeAt(n);if(In(a)&&(a=a|32),a!==r)return!1}return!0}function Md(i,e){for(;e>=0&&nt(i.charCodeAt(e));e--);return e+1}function mo(i,e){for(;e<i.length&&nt(i.charCodeAt(e));e++);return e}function va(i,e){for(;e<i.length&&te(i.charCodeAt(e));e++);return e}function Xe(i,e){if(e+=2,Ne(zi(i,e-1))){for(let o=Math.min(i.length,e+5);e<o&&Ne(zi(i,e));e++);let t=zi(i,e);nt(t)&&(e+=Bn(i,e,t))}return e}function po(i,e){for(;e<i.length;e++){let t=i.charCodeAt(e);if(!Ti(t)){if(_e(t,zi(i,e+1))){e=Xe(i,e)-1;continue}break}}return e}function ii(i,e){let t=i.charCodeAt(e);if((t===43||t===45)&&(t=i.charCodeAt(e+=1)),te(t)&&(e=va(i,e+1),t=i.charCodeAt(e)),t===46&&te(i.charCodeAt(e+1))&&(e+=2,e=va(i,e)),ut(i,e,101)){let o=0;t=i.charCodeAt(e+1),(t===45||t===43)&&(o=1,t=i.charCodeAt(e+2)),te(t)&&(e=va(i,e+1+o+1))}return e}function jn(i,e){for(;e<i.length;e++){let t=i.charCodeAt(e);if(t===41){e++;break}_e(t,zi(i,e+1))&&(e=Xe(i,e))}return e}function Li(i){if(i.length===1&&!Ne(i.charCodeAt(0)))return i[0];let e=parseInt(i,16);return(e===0||e>=55296&&e<=57343||e>1114111)&&(e=65533),String.fromCodePoint(e)}var Ft=["EOF-token","ident-token","function-token","at-keyword-token","hash-token","string-token","bad-string-token","url-token","bad-url-token","delim-token","number-token","percentage-token","dimension-token","whitespace-token","CDO-token","CDC-token","colon-token","semicolon-token","comma-token","[-token","]-token","(-token",")-token","{-token","}-token","comment-token"];function Oi(i=null,e){return i===null||i.length<e?new Uint32Array(Math.max(e+1024,16384)):i}var Nd=10,Xg=12,Id=13;function Ud(i){let e=i.source,t=e.length,o=e.length>0?Dn(e.charCodeAt(0)):0,n=Oi(i.lines,t),r=Oi(i.columns,t),a=i.startLine,s=i.startColumn;for(let c=o;c<t;c++){let l=e.charCodeAt(c);n[c]=a,r[c]=s++,(l===Nd||l===Id||l===Xg)&&(l===Id&&c+1<t&&e.charCodeAt(c+1)===Nd&&(c++,n[c]=a,r[c]=s),a++,s=1)}n[t]=a,r[t]=s,i.lines=n,i.columns=r,i.computed=!0}var Ai=class{constructor(e,t,o,n){this.setSource(e,t,o,n),this.lines=null,this.columns=null}setSource(e="",t=0,o=1,n=1){this.source=e,this.startOffset=t,this.startLine=o,this.startColumn=n,this.computed=!1}getLocation(e,t){return this.computed||Ud(this),{source:t,offset:this.startOffset+e,line:this.lines[e],column:this.columns[e]}}getLocationRange(e,t,o){return this.computed||Ud(this),{source:o,start:{offset:this.startOffset+e,line:this.lines[e],column:this.columns[e]},end:{offset:this.startOffset+t,line:this.lines[t],column:this.columns[t]}}}};var qe=16777215,$e=24,go=1,Gn=2,zt=new Uint8Array(32);zt[2]=22;zt[21]=22;zt[19]=20;zt[23]=24;var Je=new Uint8Array(32);Je[2]=go;Je[21]=go;Je[19]=go;Je[23]=go;Je[22]=Gn;Je[20]=Gn;Je[24]=Gn;function Dd(i,e,t){return i<e?e:i>t?t:i}var Mi=class{constructor(e,t){this.setSource(e,t)}reset(){this.eof=!1,this.tokenIndex=-1,this.tokenType=0,this.tokenStart=this.firstCharOffset,this.tokenEnd=this.firstCharOffset}setSource(e="",t=()=>{}){e=String(e||"");let o=e.length,n=Oi(this.offsetAndType,e.length+1),r=Oi(this.balance,e.length+1),a=0,s=-1,c=0,l=e.length;this.offsetAndType=null,this.balance=null,r.fill(0),t(e,(h,d,u)=>{let m=a++;if(n[m]=h<<$e|u,s===-1&&(s=d),r[m]=l,h===c){let p=r[l];r[l]=m,l=p,c=zt[n[p]>>$e]}else this.isBlockOpenerTokenType(h)&&(l=m,c=zt[h])}),n[a]=0<<$e|o,r[a]=a;for(let h=0;h<a;h++){let d=r[h];if(d<=h){let u=r[d];u!==h&&(r[h]=u)}else d>a&&(r[h]=a)}this.source=e,this.firstCharOffset=s===-1?0:s,this.tokenCount=a,this.offsetAndType=n,this.balance=r,this.reset(),this.next()}lookupType(e){return e+=this.tokenIndex,e<this.tokenCount?this.offsetAndType[e]>>$e:0}lookupTypeNonSC(e){for(let t=this.tokenIndex;t<this.tokenCount;t++){let o=this.offsetAndType[t]>>$e;if(o!==13&&o!==25&&e--===0)return o}return 0}lookupOffset(e){return e+=this.tokenIndex,e<this.tokenCount?this.offsetAndType[e-1]&qe:this.source.length}lookupOffsetNonSC(e){for(let t=this.tokenIndex;t<this.tokenCount;t++){let o=this.offsetAndType[t]>>$e;if(o!==13&&o!==25&&e--===0)return t-this.tokenIndex}return 0}lookupValue(e,t){return e+=this.tokenIndex,e<this.tokenCount?mt(this.source,this.offsetAndType[e-1]&qe,this.offsetAndType[e]&qe,t):!1}getTokenStart(e){return e===this.tokenIndex?this.tokenStart:e>0?e<this.tokenCount?this.offsetAndType[e-1]&qe:this.offsetAndType[this.tokenCount]&qe:this.firstCharOffset}getTokenEnd(e){return e===this.tokenIndex?this.tokenEnd:this.offsetAndType[Dd(e,0,this.tokenCount)]&qe}getTokenType(e){return e===this.tokenIndex?this.tokenType:this.offsetAndType[Dd(e,0,this.tokenCount)]>>$e}substrToCursor(e){return this.source.substring(e,this.tokenStart)}isBlockOpenerTokenType(e){return Je[e]===go}isBlockCloserTokenType(e){return Je[e]===Gn}getBlockTokenPairIndex(e){let t=this.getTokenType(e);if(Je[t]===1){let o=this.balance[e],n=this.getTokenType(o);return zt[t]===n?o:-1}else if(Je[t]===2){let o=this.balance[e],n=this.getTokenType(o);return zt[n]===t?o:-1}return-1}isBalanceEdge(e){return this.balance[this.tokenIndex]<e}isDelim(e,t){return t?this.lookupType(t)===9&&this.source.charCodeAt(this.lookupOffset(t))===e:this.tokenType===9&&this.source.charCodeAt(this.tokenStart)===e}skip(e){let t=this.tokenIndex+e;t<this.tokenCount?(this.tokenIndex=t,this.tokenStart=this.offsetAndType[t-1]&qe,t=this.offsetAndType[t],this.tokenType=t>>$e,this.tokenEnd=t&qe):(this.tokenIndex=this.tokenCount,this.next())}next(){let e=this.tokenIndex+1;e<this.tokenCount?(this.tokenIndex=e,this.tokenStart=this.tokenEnd,e=this.offsetAndType[e],this.tokenType=e>>$e,this.tokenEnd=e&qe):(this.eof=!0,this.tokenIndex=this.tokenCount,this.tokenType=0,this.tokenStart=this.tokenEnd=this.source.length)}skipSC(){for(;this.tokenType===13||this.tokenType===25;)this.next()}skipUntilBalanced(e,t){let o=e,n=0,r=0;e:for(;o<this.tokenCount;o++){if(n=this.balance[o],n<e)break e;switch(r=o>0?this.offsetAndType[o-1]&qe:this.firstCharOffset,t(this.source.charCodeAt(r))){case 1:break e;case 2:o++;break e;default:this.isBlockOpenerTokenType(this.offsetAndType[o]>>$e)&&(o=n)}}this.skip(o-this.tokenIndex)}forEachToken(e){for(let t=0,o=this.firstCharOffset;t<this.tokenCount;t++){let n=o,r=this.offsetAndType[t],a=r&qe,s=r>>$e;o=a,e(s,n,a,t)}}dump(){let e=new Array(this.tokenCount);return this.forEachToken((t,o,n,r)=>{e[r]={idx:r,type:Ft[t],chunk:this.source.substring(o,n),balance:this.balance[r]}}),e}};function Lt(i,e){function t(d){return d<s?i.charCodeAt(d):0}function o(){if(l=ii(i,l),Fi(t(l),t(l+1),t(l+2))){h=12,l=po(i,l);return}if(t(l)===37){h=11,l++;return}h=10}function n(){let d=l;if(l=po(i,l),mt(i,d,l,"url")&&t(l)===40){if(l=mo(i,l+1),t(l)===34||t(l)===39){h=2,l=d+4;return}a();return}if(t(l)===40){h=2,l++;return}h=1}function r(d){for(d||(d=t(l++)),h=5;l<i.length;l++){let u=i.charCodeAt(l);switch(Wn(u)){case d:l++;return;case uo:if(ho(u)){l+=Bn(i,l,u),h=6;return}break;case 92:if(l===i.length-1)break;let m=t(l+1);ho(m)?l+=Bn(i,l+1,m):_e(u,m)&&(l=Xe(i,l)-1);break}}}function a(){for(h=7,l=mo(i,l);l<i.length;l++){let d=i.charCodeAt(l);switch(Wn(d)){case 41:l++;return;case uo:if(l=mo(i,l),t(l)===41||l>=i.length){l<i.length&&l++;return}l=jn(i,l),h=8;return;case 34:case 39:case 40:case _a:l=jn(i,l),h=8;return;case 92:if(_e(d,t(l+1))){l=Xe(i,l)-1;break}l=jn(i,l),h=8;return}}}i=String(i||"");let s=i.length,c=Dn(t(0)),l=c,h;for(;l<s;){let d=i.charCodeAt(l);switch(Wn(d)){case uo:h=13,l=mo(i,l+1);break;case 34:r();break;case 35:Ti(t(l+1))||_e(t(l+1),t(l+2))?(h=4,l=po(i,l+1)):(h=9,l++);break;case 39:r();break;case 40:h=21,l++;break;case 41:h=22,l++;break;case 43:Un(d,t(l+1),t(l+2))?o():(h=9,l++);break;case 44:h=18,l++;break;case 45:Un(d,t(l+1),t(l+2))?o():t(l+1)===45&&t(l+2)===62?(h=15,l=l+3):Fi(d,t(l+1),t(l+2))?n():(h=9,l++);break;case 46:Un(d,t(l+1),t(l+2))?o():(h=9,l++);break;case 47:t(l+1)===42?(h=25,l=i.indexOf("*/",l+2),l=l===-1?i.length:l+2):(h=9,l++);break;case 58:h=16,l++;break;case 59:h=17,l++;break;case 60:t(l+1)===33&&t(l+2)===45&&t(l+3)===45?(h=14,l=l+4):(h=9,l++);break;case 64:Fi(t(l+1),t(l+2),t(l+3))?(h=3,l=po(i,l+1)):(h=9,l++);break;case 91:h=19,l++;break;case 92:_e(d,t(l+1))?n():(h=9,l++);break;case 93:h=20,l++;break;case 123:h=23,l++;break;case 125:h=24,l++;break;case ba:o();break;case Hn:n();break;default:h=9,l++}e(h,c,c=l)}}var Ni=null,pe=class i{static createItem(e){return{prev:null,next:null,data:e}}constructor(){this.head=null,this.tail=null,this.cursor=null}createItem(e){return i.createItem(e)}allocateCursor(e,t){let o;return Ni!==null?(o=Ni,Ni=Ni.cursor,o.prev=e,o.next=t,o.cursor=this.cursor):o={prev:e,next:t,cursor:this.cursor},this.cursor=o,o}releaseCursor(){let{cursor:e}=this;this.cursor=e.cursor,e.prev=null,e.next=null,e.cursor=Ni,Ni=e}updateCursors(e,t,o,n){let{cursor:r}=this;for(;r!==null;)r.prev===e&&(r.prev=t),r.next===o&&(r.next=n),r=r.cursor}*[Symbol.iterator](){for(let e=this.head;e!==null;e=e.next)yield e.data}get size(){let e=0;for(let t=this.head;t!==null;t=t.next)e++;return e}get isEmpty(){return this.head===null}get first(){return this.head&&this.head.data}get last(){return this.tail&&this.tail.data}fromArray(e){let t=null;this.head=null;for(let o of e){let n=i.createItem(o);t!==null?t.next=n:this.head=n,n.prev=t,t=n}return this.tail=t,this}toArray(){return[...this]}toJSON(){return[...this]}forEach(e,t=this){let o=this.allocateCursor(null,this.head);for(;o.next!==null;){let n=o.next;o.next=n.next,e.call(t,n.data,n,this)}this.releaseCursor()}forEachRight(e,t=this){let o=this.allocateCursor(this.tail,null);for(;o.prev!==null;){let n=o.prev;o.prev=n.prev,e.call(t,n.data,n,this)}this.releaseCursor()}reduce(e,t,o=this){let n=this.allocateCursor(null,this.head),r=t,a;for(;n.next!==null;)a=n.next,n.next=a.next,r=e.call(o,r,a.data,a,this);return this.releaseCursor(),r}reduceRight(e,t,o=this){let n=this.allocateCursor(this.tail,null),r=t,a;for(;n.prev!==null;)a=n.prev,n.prev=a.prev,r=e.call(o,r,a.data,a,this);return this.releaseCursor(),r}some(e,t=this){for(let o=this.head;o!==null;o=o.next)if(e.call(t,o.data,o,this))return!0;return!1}map(e,t=this){let o=new i;for(let n=this.head;n!==null;n=n.next)o.appendData(e.call(t,n.data,n,this));return o}filter(e,t=this){let o=new i;for(let n=this.head;n!==null;n=n.next)e.call(t,n.data,n,this)&&o.appendData(n.data);return o}nextUntil(e,t,o=this){if(e===null)return;let n=this.allocateCursor(null,e);for(;n.next!==null;){let r=n.next;if(n.next=r.next,t.call(o,r.data,r,this))break}this.releaseCursor()}prevUntil(e,t,o=this){if(e===null)return;let n=this.allocateCursor(e,null);for(;n.prev!==null;){let r=n.prev;if(n.prev=r.prev,t.call(o,r.data,r,this))break}this.releaseCursor()}clear(){this.head=null,this.tail=null}copy(){let e=new i;for(let t of this)e.appendData(t);return e}prepend(e){return this.updateCursors(null,e,this.head,e),this.head!==null?(this.head.prev=e,e.next=this.head):this.tail=e,this.head=e,this}prependData(e){return this.prepend(i.createItem(e))}append(e){return this.insert(e)}appendData(e){return this.insert(i.createItem(e))}insert(e,t=null){if(t!==null)if(this.updateCursors(t.prev,e,t,e),t.prev===null){if(this.head!==t)throw new Error("before doesn't belong to list");this.head=e,t.prev=e,e.next=t,this.updateCursors(null,e)}else t.prev.next=e,e.prev=t.prev,t.prev=e,e.next=t;else this.updateCursors(this.tail,e,null,e),this.tail!==null?(this.tail.next=e,e.prev=this.tail):this.head=e,this.tail=e;return this}insertData(e,t){return this.insert(i.createItem(e),t)}remove(e){if(this.updateCursors(e,e.prev,e,e.next),e.prev!==null)e.prev.next=e.next;else{if(this.head!==e)throw new Error("item doesn't belong to list");this.head=e.next}if(e.next!==null)e.next.prev=e.prev;else{if(this.tail!==e)throw new Error("item doesn't belong to list");this.tail=e.prev}return e.prev=null,e.next=null,e}push(e){this.insert(i.createItem(e))}pop(){return this.tail!==null?this.remove(this.tail):null}unshift(e){this.prepend(i.createItem(e))}shift(){return this.head!==null?this.remove(this.head):null}prependList(e){return this.insertList(e,this.head)}appendList(e){return this.insertList(e)}insertList(e,t){return e.head===null?this:(t!=null?(this.updateCursors(t.prev,e.tail,t,e.head),t.prev!==null?(t.prev.next=e.head,e.head.prev=t.prev):this.head=e.head,t.prev=e.tail,e.tail.next=t):(this.updateCursors(this.tail,e.tail,null,e.head),this.tail!==null?(this.tail.next=e.head,e.head.prev=this.tail):this.head=e.head,this.tail=e.tail),e.head=null,e.tail=null,this)}replace(e,t){"head"in t?this.insertList(t,e):this.insert(t,e),this.remove(e)}};function oi(i,e){let t=Object.create(SyntaxError.prototype),o=new Error;return Object.assign(t,{name:i,message:e,get stack(){return(o.stack||"").replace(/^(.+\n){1,3}/,`${i}: ${e}
`)}})}var wa=100,Hd=60,Wd="    ";function Bd({source:i,line:e,column:t,baseLine:o,baseColumn:n},r){function a(p,g){return l.slice(p,g).map((f,y)=>String(p+y+1).padStart(u)+" |"+f).join(`
`)}let s=`
`.repeat(Math.max(o-1,0)),c=" ".repeat(Math.max(n-1,0)),l=(s+c+i).split(/\r\n?|\n|\f/),h=Math.max(1,e-r)-1,d=Math.min(e+r,l.length+1),u=Math.max(4,String(d).length)+1,m=0;t+=(Wd.length-1)*(l[e-1].substr(0,t-1).match(/\t/g)||[]).length,t>wa&&(m=t-Hd+3,t=Hd-2);for(let p=h;p<=d;p++)p>=0&&p<l.length&&(l[p]=l[p].replace(/\t/g,Wd),l[p]=(m>0&&l[p].length>m?"\u2026":"")+l[p].substr(m,wa-2)+(l[p].length>m+wa-1?"\u2026":""));return[a(h,e),new Array(t+u+2).join("-")+"^",a(e,d)].filter(Boolean).join(`
`).replace(/^(\s+\d+\s+\|\n)+/,"").replace(/\n(\s+\d+\s+\|)+$/,"")}function xa(i,e,t,o,n,r=1,a=1){return Object.assign(oi("SyntaxError",i),{source:e,offset:t,line:o,column:n,sourceFragment(c){return Bd({source:e,line:o,column:n,baseLine:r,baseColumn:a},isNaN(c)?0:c)},get formattedMessage(){return`Parse error: ${i}
`+Bd({source:e,line:o,column:n,baseLine:r,baseColumn:a},2)}})}function jd(i){let e=this.createList(),t=!1,o={recognizer:i};for(;!this.eof;){switch(this.tokenType){case 25:this.next();continue;case 13:t=!0,this.next();continue}let n=i.getNode.call(this,o);if(n===void 0)break;t&&(i.onWhiteSpace&&i.onWhiteSpace.call(this,n,e,o),t=!1),e.push(n)}return t&&i.onWhiteSpace&&i.onWhiteSpace.call(this,null,e,o),e}var Ii=()=>{},qg=33,$g=35,ka=59,Gd=123,Vd=0,Jg={createList(){return[]},createSingleNodeList(i){return[i]},getFirstListNode(i){return i&&i[0]||null},getLastListNode(i){return i&&i.length>0?i[i.length-1]:null}},Zg={createList(){return new pe},createSingleNodeList(i){return new pe().appendData(i)},getFirstListNode(i){return i&&i.first},getLastListNode(i){return i&&i.last}};function Qg(i){return function(){return this[i]()}}function Ca(i){let e=Object.create(null);for(let t of Object.keys(i)){let o=i[t],n=o.parse||o;n&&(e[t]=n)}return e}function ef(i){let e={context:Object.create(null),features:Object.assign(Object.create(null),i.features),scope:Object.assign(Object.create(null),i.scope),atrule:Ca(i.atrule),pseudo:Ca(i.pseudo),node:Ca(i.node)};for(let[t,o]of Object.entries(i.parseContext))switch(typeof o){case"function":e.context[t]=o;break;case"string":e.context[t]=Qg(o);break}return{config:e,...e,...e.node}}function Kd(i){let e="",t="<unknown>",o=!1,n=Ii,r=!1,a=new Ai,s=Object.assign(new Mi,ef(i||{}),{parseAtrulePrelude:!0,parseRulePrelude:!0,parseValue:!0,parseCustomProperty:!1,readSequence:jd,consumeUntilBalanceEnd:()=>0,consumeUntilLeftCurlyBracket(h){return h===Gd?1:0},consumeUntilLeftCurlyBracketOrSemicolon(h){return h===Gd||h===ka?1:0},consumeUntilExclamationMarkOrSemicolon(h){return h===qg||h===ka?1:0},consumeUntilSemicolonIncluded(h){return h===ka?2:0},createList:Ii,createSingleNodeList:Ii,getFirstListNode:Ii,getLastListNode:Ii,parseWithFallback(h,d){let u=this.tokenIndex;try{return h.call(this)}catch(m){if(r)throw m;this.skip(u-this.tokenIndex);let p=d.call(this);return r=!0,n(m,p),r=!1,p}},lookupNonWSType(h){let d;do if(d=this.lookupType(h++),d!==13&&d!==25)return d;while(d!==Vd);return Vd},charCodeAt(h){return h>=0&&h<e.length?e.charCodeAt(h):0},substring(h,d){return e.substring(h,d)},substrToCursor(h){return this.source.substring(h,this.tokenStart)},cmpChar(h,d){return ut(e,h,d)},cmpStr(h,d,u){return mt(e,h,d,u)},consume(h){let d=this.tokenStart;return this.eat(h),this.substrToCursor(d)},consumeFunctionName(){let h=e.substring(this.tokenStart,this.tokenEnd-1);return this.eat(2),h},consumeNumber(h){let d=e.substring(this.tokenStart,ii(e,this.tokenStart));return this.eat(h),d},eat(h){if(this.tokenType!==h){let d=Ft[h].slice(0,-6).replace(/-/g," ").replace(/^./,p=>p.toUpperCase()),u=`${/[[\](){}]/.test(d)?`"${d}"`:d} is expected`,m=this.tokenStart;switch(h){case 1:this.tokenType===2||this.tokenType===7?(m=this.tokenEnd-1,u="Identifier is expected but function found"):u="Identifier is expected";break;case 4:this.isDelim($g)&&(this.next(),m++,u="Name is expected");break;case 11:this.tokenType===10&&(m=this.tokenEnd,u="Percent sign is expected");break}this.error(u,m)}this.next()},eatIdent(h){(this.tokenType!==1||this.lookupValue(0,h)===!1)&&this.error(`Identifier "${h}" is expected`),this.next()},eatDelim(h){this.isDelim(h)||this.error(`Delim "${String.fromCharCode(h)}" is expected`),this.next()},getLocation(h,d){return o?a.getLocationRange(h,d,t):null},getLocationFromList(h){if(o){let d=this.getFirstListNode(h),u=this.getLastListNode(h);return a.getLocationRange(d!==null?d.loc.start.offset-a.startOffset:this.tokenStart,u!==null?u.loc.end.offset-a.startOffset:this.tokenStart,t)}return null},error(h,d){let u=typeof d<"u"&&d<e.length?a.getLocation(d):this.eof?a.getLocation(Md(e,e.length-1)):a.getLocation(this.tokenStart);throw new xa(h||"Unexpected input",e,u.offset,u.line,u.column,a.startLine,a.startColumn)}}),c=()=>({filename:t,source:e,tokenCount:s.tokenCount,getTokenType:h=>s.getTokenType(h),getTokenTypeName:h=>Ft[s.getTokenType(h)],getTokenStart:h=>s.getTokenStart(h),getTokenEnd:h=>s.getTokenEnd(h),getTokenValue:h=>s.source.substring(s.getTokenStart(h),s.getTokenEnd(h)),substring:(h,d)=>s.source.substring(h,d),balance:s.balance.subarray(0,s.tokenCount+1),isBlockOpenerTokenType:s.isBlockOpenerTokenType,isBlockCloserTokenType:s.isBlockCloserTokenType,getBlockTokenPairIndex:h=>s.getBlockTokenPairIndex(h),getLocation:h=>a.getLocation(h,t),getRangeLocation:(h,d)=>a.getLocationRange(h,d,t)});return Object.assign(function(h,d){e=h,d=d||{},s.setSource(e,Lt),a.setSource(e,d.offset,d.line,d.column),t=d.filename||"<unknown>",o=!!d.positions,n=typeof d.onParseError=="function"?d.onParseError:Ii,r=!1,s.parseAtrulePrelude="parseAtrulePrelude"in d?!!d.parseAtrulePrelude:!0,s.parseRulePrelude="parseRulePrelude"in d?!!d.parseRulePrelude:!0,s.parseValue="parseValue"in d?!!d.parseValue:!0,s.parseCustomProperty="parseCustomProperty"in d?!!d.parseCustomProperty:!1;let{context:u="default",list:m=!0,onComment:p,onToken:g}=d;if(!(u in s.context))throw new Error("Unknown context `"+u+"`");Object.assign(s,m?Zg:Jg),Array.isArray(g)?s.forEachToken((y,w,x)=>{g.push({type:y,start:w,end:x})}):typeof g=="function"&&s.forEachToken(g.bind(c())),typeof p=="function"&&s.forEachToken((y,w,x)=>{if(y===25){let C=s.getLocation(w,x),T=mt(e,x-2,x,"*/")?e.slice(w+2,x-2):e.slice(w+2,x);p(T,C)}});let f=s.context[u].call(s,d);return s.eof||s.error(),f},{SyntaxError:xa,config:s.config})}var mu=fp(du(),1),uu=new Set(["Atrule","Selector","Declaration"]);function pu(i){let e=new mu.SourceMapGenerator,t={line:1,column:0},o={line:0,column:0},n={line:1,column:0},r={generated:n},a=1,s=0,c=!1,l=i.node;i.node=function(u){if(u.loc&&u.loc.start&&uu.has(u.type)){let m=u.loc.start.line,p=u.loc.start.column-1;(o.line!==m||o.column!==p)&&(o.line=m,o.column=p,t.line=a,t.column=s,c&&(c=!1,(t.line!==n.line||t.column!==n.column)&&e.addMapping(r)),c=!0,e.addMapping({source:u.loc.source,original:o,generated:t}))}l.call(this,u),c&&uu.has(u.type)&&(n.line=a,n.column=s)};let h=i.emit;i.emit=function(u,m,p){for(let g=0;g<u.length;g++)u.charCodeAt(g)===10?(a++,s=0):s++;h(u,m,p)};let d=i.result;return i.result=function(){return c&&e.addMapping(r),{css:d(),map:e}},i}var Xn={};_(Xn,{safe:()=>Oa,spec:()=>xf});var _f=43,vf=45,La=(i,e)=>(i===9&&(i=e),typeof i=="string"&&(i=Math.min(i.charCodeAt(0),128)<<6),i<<1),gu=[[1,1],[1,2],[1,7],[1,8],[1,"-"],[1,10],[1,11],[1,12],[1,15],[1,21],[3,1],[3,2],[3,7],[3,8],[3,"-"],[3,10],[3,11],[3,12],[3,15],[4,1],[4,2],[4,7],[4,8],[4,"-"],[4,10],[4,11],[4,12],[4,15],[12,1],[12,2],[12,7],[12,8],[12,"-"],[12,10],[12,11],[12,12],[12,15],["#",1],["#",2],["#",7],["#",8],["#","-"],["#",10],["#",11],["#",12],["#",15],["-",1],["-",2],["-",7],["-",8],["-","-"],["-",10],["-",11],["-",12],["-",15],[10,1],[10,2],[10,7],[10,8],[10,10],[10,11],[10,12],[10,"%"],[10,15],["@",1],["@",2],["@",7],["@",8],["@","-"],["@",15],[".",10],[".",11],[".",12],["+",10],["+",11],["+",12],["/","*"]],wf=gu.concat([[1,4],[12,4],[4,4],[3,21],[3,5],[3,16],[11,11],[11,12],[11,2],[11,"-"],[22,1],[22,2],[22,11],[22,12],[22,4],[22,"-"]]);function fu(i){let e=new Set(i.map(([t,o])=>La(t)<<16|La(o)));return function(t,o,n){let r=La(o,n),a=n.charCodeAt(0),s=a===vf&&o!==1&&o!==2&&o!==15||a===_f?e.has((t&65534)<<16|a<<7):e.has((t&65534)<<16|r);return r|s}}var xf=fu(gu),Oa=fu(wf);var kf=92;function Cf(i,e){if(typeof e=="function"){let t=null;i.children.forEach(o=>{t!==null&&e.call(this,t),this.node(o),t=o});return}i.children.forEach(this.node,this)}function yu(i){let e=new Map;for(let[t,o]of Object.entries(i.node))typeof(o.generate||o)=="function"&&e.set(t,o.generate||o);return function(t,o){let n="",r=0,a={node(c){if(e.has(c.type))e.get(c.type).call(s,c);else throw new Error("Unknown node type: "+c.type)},tokenBefore:Oa,token(c,l,h){r=this.tokenBefore(r,c,l),!h&&r&1&&this.emit(" ",13,!0),this.emit(l,c,!1),c===9&&l.charCodeAt(0)===kf&&this.emit(`
`,13,!0)},emit(c){n+=c},result(){return n}};o&&(typeof o.decorator=="function"&&(a=o.decorator(a)),o.sourceMap&&(a=pu(a)),o.mode in Xn&&(a.tokenBefore=Xn[o.mode]));let s={node:c=>a.node(c),children:Cf,token:(c,l)=>a.token(c,l),tokenize:c=>Lt(c,(l,h,d)=>{a.token(l,c.slice(h,d),h!==0)})};return a.node(t),a.result()}}function Su(i){return{fromPlainObject(e){return i(e,{enter(t){t.children&&!(t.children instanceof pe)&&(t.children=new pe().fromArray(t.children))}}),e},toPlainObject(e){return i(e,{leave(t){t.children&&t.children instanceof pe&&(t.children=t.children.toArray())}}),e}}}var{hasOwnProperty:Aa}=Object.prototype,So=function(){};function bu(i){return typeof i=="function"?i:So}function _u(i,e){return function(t,o,n){t.type===e&&i.call(this,t,o,n)}}function Rf(i,e){let t=e.structure,o=[];for(let n in t){if(Aa.call(t,n)===!1)continue;let r=t[n],a={name:n,type:!1,nullable:!1};Array.isArray(r)||(r=[r]);for(let s of r)s===null?a.nullable=!0:typeof s=="string"?a.type="node":Array.isArray(s)&&(a.type="list");a.type&&o.push(a)}return o.length?{context:e.walkContext,fields:o}:null}function Pf(i){let e={};for(let t in i.node)if(Aa.call(i.node,t)){let o=i.node[t];if(!o.structure)throw new Error("Missed `structure` field in `"+t+"` node type definition");e[t]=Rf(t,o)}return e}function vu(i,e){let t=i.fields.slice(),o=i.context,n=typeof o=="string";return e&&t.reverse(),function(r,a,s,c){let l;n&&(l=a[o],a[o]=r);for(let h of t){let d=r[h.name];if(!h.nullable||d){if(h.type==="list"){if(e?d.reduceRight(c,!1):d.reduce(c,!1))return!0}else if(s(d))return!0}}n&&(a[o]=l)}}function wu({StyleSheet:i,Atrule:e,Rule:t,Block:o,DeclarationList:n}){return{Atrule:{StyleSheet:i,Atrule:e,Rule:t,Block:o},Rule:{StyleSheet:i,Atrule:e,Rule:t,Block:o},Declaration:{StyleSheet:i,Atrule:e,Rule:t,Block:o,DeclarationList:n}}}function xu(i){let e=Pf(i),t={},o={},n=Symbol("break-walk"),r=Symbol("skip-node");for(let l in e)Aa.call(e,l)&&e[l]!==null&&(t[l]=vu(e[l],!1),o[l]=vu(e[l],!0));let a=wu(t),s=wu(o),c=function(l,h){function d(y,w,x){let C=u.call(f,y,w,x);return C===n?!0:C===r?!1:!!(p.hasOwnProperty(y.type)&&p[y.type](y,f,d,g)||m.call(f,y,w,x)===n)}let u=So,m=So,p=t,g=(y,w,x,C)=>y||d(w,x,C),f={break:n,skip:r,root:l,stylesheet:null,atrule:null,atrulePrelude:null,rule:null,selector:null,block:null,declaration:null,function:null};if(typeof h=="function")u=h;else if(h&&(u=bu(h.enter),m=bu(h.leave),h.reverse&&(p=o),h.visit)){if(a.hasOwnProperty(h.visit))p=h.reverse?s[h.visit]:a[h.visit];else if(!e.hasOwnProperty(h.visit))throw new Error("Bad value `"+h.visit+"` for `visit` option (should be: "+Object.keys(e).sort().join(", ")+")");u=_u(u,h.visit),m=_u(m,h.visit)}if(u===So&&m===So)throw new Error("Neither `enter` nor `leave` walker handler is set or both aren't a function");d(l)};return c.break=n,c.skip=r,c.find=function(l,h){let d=null;return c(l,function(u,m,p){if(h.call(this,u,m,p))return d=u,n}),d},c.findLast=function(l,h){let d=null;return c(l,{reverse:!0,enter(u,m,p){if(h.call(this,u,m,p))return d=u,n}}),d},c.findAll=function(l,h){let d=[];return c(l,function(u,m,p){h.call(this,u,m,p)&&d.push(u)}),d},c}function Ef(i){return i}function Tf(i){let{min:e,max:t,comma:o}=i;return e===0&&t===0?o?"#?":"*":e===0&&t===1?"?":e===1&&t===0?o?"#":"+":e===1&&t===1?"":(o?"#":"")+(e===t?"{"+e+"}":"{"+e+","+(t!==0?t:"")+"}")}function Ff(i){if(i.type==="Range")return" ["+(i.min===null?"-\u221E":i.min)+","+(i.max===null?"\u221E":i.max)+"]";throw new Error("Unknown node type `"+i.type+"`")}function zf(i,e,t,o){let n=i.combinator===" "||o?i.combinator:" "+i.combinator+" ",r=i.terms.map(a=>qn(a,e,t,o)).join(n);return i.explicit||t?(o||r[0]===","?"[":"[ ")+r+(o?"]":" ]"):r}function qn(i,e,t,o){let n;switch(i.type){case"Group":n=zf(i,e,t,o)+(i.disallowEmpty?"!":"");break;case"Multiplier":return qn(i.term,e,t,o)+e(Tf(i),i);case"Boolean":n="<boolean-expr["+qn(i.term,e,t,o)+"]>";break;case"Type":n="<"+i.name+(i.opts?e(Ff(i.opts),i.opts):"")+">";break;case"Property":n="<'"+i.name+"'>";break;case"Keyword":n=i.name;break;case"AtKeyword":n="@"+i.name;break;case"Function":n=i.name+"(";break;case"String":case"Token":n=i.value;break;case"Comma":n=",";break;default:throw new Error("Unknown node type `"+i.type+"`")}return e(n,i)}function ri(i,e){let t=Ef,o=!1,n=!1;return typeof e=="function"?t=e:e&&(o=!!e.forceBraces,n=!!e.compact,typeof e.decorate=="function"&&(t=e.decorate)),qn(i,t,o,n)}var ku={offset:0,line:1,column:1};function Lf(i,e){let t=i.tokens,o=i.longestMatch,n=o<t.length&&t[o].node||null,r=n!==e?n:null,a=0,s=0,c=0,l="",h,d;for(let u=0;u<t.length;u++){let m=t[u].value;u===o&&(s=m.length,a=l.length),r!==null&&t[u].node===r&&(u<=o?c++:c=0),l+=m}return o===t.length||c>1?(h=$n(r||e,"end")||bo(ku,l),d=bo(h)):(h=$n(r,"start")||bo($n(e,"start")||ku,l.slice(0,a)),d=$n(r,"end")||bo(h,l.substr(a,s))),{css:l,mismatchOffset:a,mismatchLength:s,start:h,end:d}}function $n(i,e){let t=i&&i.loc&&i.loc[e];return t?"line"in t?bo(t):t:null}function bo({offset:i,line:e,column:t},o){let n={offset:i,line:e,column:t};if(o){let r=o.split(/\n|\r\n?|\f/);n.offset+=o.length,n.line+=r.length-1,n.column=r.length===1?n.column+o.length:r.pop().length+1}return n}var Di=function(i,e){let t=oi("SyntaxReferenceError",i+(e?" `"+e+"`":""));return t.reference=e,t},Cu=function(i,e,t,o){let n=oi("SyntaxMatchError",i),{css:r,mismatchOffset:a,mismatchLength:s,start:c,end:l}=Lf(o,t);return n.rawMessage=i,n.syntax=e?ri(e):"<generic>",n.css=r,n.mismatchOffset=a,n.mismatchLength=s,n.message=i+`
  syntax: `+n.syntax+`
   value: `+(r||"<empty string>")+`
  --------`+new Array(n.mismatchOffset+1).join("-")+"^",Object.assign(n,c),n.loc={source:t&&t.loc&&t.loc.source||"<unknown>",start:c,end:l},n};var Jn=new Map,Hi=new Map,Zn=45,_o=Af,Qn=Mf,Of=Ma;function vo(i,e){return e=e||0,i.length-e>=2&&i.charCodeAt(e)===Zn&&i.charCodeAt(e+1)===Zn}function Ma(i,e){if(e=e||0,i.length-e>=3&&i.charCodeAt(e)===Zn&&i.charCodeAt(e+1)!==Zn){let t=i.indexOf("-",e+2);if(t!==-1)return i.substring(e,t+1)}return""}function Af(i){if(Jn.has(i))return Jn.get(i);let e=i.toLowerCase(),t=Jn.get(e);if(t===void 0){let o=vo(e,0),n=o?"":Ma(e,0);t=Object.freeze({basename:e.substr(n.length),name:e,prefix:n,vendor:n,custom:o})}return Jn.set(i,t),t}function Mf(i){if(Hi.has(i))return Hi.get(i);let e=i,t=i[0];t==="/"?t=i[1]==="/"?"//":"/":t!=="_"&&t!=="*"&&t!=="$"&&t!=="#"&&t!=="+"&&t!=="&"&&(t="");let o=vo(e,t.length);if(!o&&(e=e.toLowerCase(),Hi.has(e))){let s=Hi.get(e);return Hi.set(i,s),s}let n=o?"":Ma(e,t.length),r=e.substr(0,t.length+n.length),a=Object.freeze({basename:e.substr(r.length),name:e.substr(t.length),hack:t,vendor:n,prefix:r,custom:o});return Hi.set(i,a),a}var Wi=["initial","inherit","unset","revert","revert-layer"];var xo=43,rt=45,Na=110,Bi=!0,If=!1;function Ua(i,e){return i!==null&&i.type===9&&i.value.charCodeAt(0)===e}function wo(i,e,t){for(;i!==null&&(i.type===13||i.type===25);)i=t(++e);return e}function Ot(i,e,t,o){if(!i)return 0;let n=i.value.charCodeAt(e);if(n===xo||n===rt){if(t)return 0;e++}for(;e<i.value.length;e++)if(!te(i.value.charCodeAt(e)))return 0;return o+1}function Ia(i,e,t){let o=!1,n=wo(i,e,t);if(i=t(n),i===null)return e;if(i.type!==10)if(Ua(i,xo)||Ua(i,rt)){if(o=!0,n=wo(t(++n),n,t),i=t(n),i===null||i.type!==10)return 0}else return e;if(!o){let r=i.value.charCodeAt(0);if(r!==xo&&r!==rt)return 0}return Ot(i,o?0:1,o,n)}function Da(i,e){let t=0;if(!i)return 0;if(i.type===10)return Ot(i,0,If,t);if(i.type===1&&i.value.charCodeAt(0)===rt){if(!ut(i.value,1,Na))return 0;switch(i.value.length){case 2:return Ia(e(++t),t,e);case 3:return i.value.charCodeAt(2)!==rt?0:(t=wo(e(++t),t,e),i=e(t),Ot(i,0,Bi,t));default:return i.value.charCodeAt(2)!==rt?0:Ot(i,3,Bi,t)}}else if(i.type===1||Ua(i,xo)&&e(t+1).type===1){if(i.type!==1&&(i=e(++t)),i===null||!ut(i.value,0,Na))return 0;switch(i.value.length){case 1:return Ia(e(++t),t,e);case 2:return i.value.charCodeAt(1)!==rt?0:(t=wo(e(++t),t,e),i=e(t),Ot(i,0,Bi,t));default:return i.value.charCodeAt(1)!==rt?0:Ot(i,2,Bi,t)}}else if(i.type===12){let o=i.value.charCodeAt(0),n=o===xo||o===rt?1:0,r=n;for(;r<i.value.length&&te(i.value.charCodeAt(r));r++);return r===n||!ut(i.value,r,Na)?0:r+1===i.value.length?Ia(e(++t),t,e):i.value.charCodeAt(r+1)!==rt?0:r+2===i.value.length?(t=wo(e(++t),t,e),i=e(t),Ot(i,0,Bi,t)):Ot(i,r+2,Bi,t)}return 0}var Uf=43,Ru=45,Pu=63,Df=117;function Ha(i,e){return i!==null&&i.type===9&&i.value.charCodeAt(0)===e}function Hf(i,e){return i.value.charCodeAt(0)===e}function ko(i,e,t){let o=0;for(let n=e;n<i.value.length;n++){let r=i.value.charCodeAt(n);if(r===Ru&&t&&o!==0)return ko(i,e+o+1,!1),6;if(!Ne(r)||++o>6)return 0}return o}function er(i,e,t){if(!i)return 0;for(;Ha(t(e),Pu);){if(++i>6)return 0;e++}return e}function Wa(i,e){let t=0;if(i===null||i.type!==1||!ut(i.value,0,Df)||(i=e(++t),i===null))return 0;if(Ha(i,Uf))return i=e(++t),i===null?0:i.type===1?er(ko(i,0,!0),++t,e):Ha(i,Pu)?er(1,++t,e):0;if(i.type===10){let o=ko(i,1,!0);return o===0?0:(i=e(++t),i===null?t:i.type===12||i.type===10?!Hf(i,Ru)||!ko(i,1,!1)?0:t+1:er(o,t,e))}return i.type===12?er(ko(i,1,!0),++t,e):0}var Ba=["calc(","-moz-calc(","-webkit-calc("],ja=["min(","max(","clamp("],Ga=["round(","mod(","rem("],Wf=["sin(","cos(","tan("],Bf=["asin(","acos(","atan(","atan2("],jf=["pow(","sqrt(","log(","exp(","sign("],Va=["hypot("],Ka=["abs("],Eu=[...Ba,...ja,...Ga,...Wf,...jf,...Va,...Ka],Gf=[...Ba,...ja,...Ga,...Va,...Ka],ft=[...Ba,...ja,...Ga,...Bf,...Va,...Ka],Ya=new Map([[2,22],[21,22],[19,20],[23,24]]);function Ze(i,e){return e<i.length?i.charCodeAt(e):0}function Tu(i,e){return mt(i,0,i.length,e)}function Fu(i,e){for(let t=0;t<e.length;t++)if(Tu(i,e[t]))return!0;return!1}function zu(i,e){return e!==i.length-2?!1:Ze(i,e)===92&&te(Ze(i,e+1))}function tr(i,e,t){if(i&&i.type==="Range"){let o=Number(t!==void 0&&t!==e.length?e.substr(0,t):e);if(isNaN(o)||i.min!==null&&o<i.min&&typeof i.min!="string"||i.max!==null&&o>i.max&&typeof i.max!="string")return!0}return!1}function Vf(i,e){let t=0,o=[],n=0;e:do{switch(i.type){case 24:case 22:case 20:if(i.type!==t)break e;if(t=o.pop(),o.length===0){n++;break e}break;case 2:case 21:case 19:case 23:o.push(t),t=Ya.get(i.type);break}n++}while(i=e(n));return n}function Ye(i,e){return function(t,o,n){return t===null?0:t.type===2&&Fu(t.value,e)?Vf(t,o):i(t,o,n)}}function G(i){return function(e){return e===null||e.type!==i?0:1}}function Kf(i){if(i===null||i.type!==1)return 0;let e=i.value.toLowerCase();return Fu(e,Wi)||Tu(e,"default")?0:1}function Lu(i){return i===null||i.type!==1||Ze(i.value,0)!==45||Ze(i.value,1)!==45?0:1}function Yf(i){return!Lu(i)||i.value==="--"?0:1}function Xf(i){if(i===null||i.type!==4)return 0;let e=i.value.length;if(e!==4&&e!==5&&e!==7&&e!==9)return 0;for(let t=1;t<e;t++)if(!Ne(Ze(i.value,t)))return 0;return 1}function qf(i){return i===null||i.type!==4||!Fi(Ze(i.value,1),Ze(i.value,2),Ze(i.value,3))?0:1}function $f(i,e){if(!i)return 0;let t=0,o=[],n=0;e:do{switch(i.type){case 6:case 8:break e;case 24:case 22:case 20:if(i.type!==t)break e;t=o.pop();break;case 17:if(t===0)break e;break;case 9:if(t===0&&i.value==="!")break e;break;case 2:case 21:case 19:case 23:o.push(t),t=Ya.get(i.type);break}n++}while(i=e(n));return n}function Jf(i,e){if(!i)return 0;let t=0,o=[],n=0;e:do{switch(i.type){case 6:case 8:break e;case 24:case 22:case 20:if(i.type!==t)break e;t=o.pop();break;case 2:case 21:case 19:case 23:o.push(t),t=Ya.get(i.type);break}n++}while(i=e(n));return n}function yt(i){return i&&(i=new Set(i)),function(e,t,o){if(e===null||e.type!==12)return 0;let n=ii(e.value,0);if(i!==null){let r=e.value.indexOf("\\",n),a=r===-1||!zu(e.value,r)?e.value.substr(n):e.value.substring(n,r);if(i.has(a.toLowerCase())===!1)return 0}return tr(o,e.value,n)?0:1}}function Zf(i,e,t){return i===null||i.type!==11||tr(t,i.value,i.value.length-1)?0:1}function Ou(i){return typeof i!="function"&&(i=function(){return 0}),function(e,t,o){return e!==null&&e.type===10&&Number(e.value)===0?1:i(e,t,o)}}function Qf(i,e,t){if(i===null)return 0;let o=ii(i.value,0);return!(o===i.value.length)&&!zu(i.value,o)||tr(t,i.value,o)?0:1}function ey(i,e,t){if(i===null||i.type!==10)return 0;let o=Ze(i.value,0)===43||Ze(i.value,0)===45?1:0;for(;o<i.value.length;o++)if(!te(Ze(i.value,o)))return 0;return tr(t,i.value,o)?0:1}var ty={"ident-token":G(1),"function-token":G(2),"at-keyword-token":G(3),"hash-token":G(4),"string-token":G(5),"bad-string-token":G(6),"url-token":G(7),"bad-url-token":G(8),"delim-token":G(9),"number-token":G(10),"percentage-token":G(11),"dimension-token":G(12),"whitespace-token":G(13),"CDO-token":G(14),"CDC-token":G(15),"colon-token":G(16),"semicolon-token":G(17),"comma-token":G(18),"[-token":G(19),"]-token":G(20),"(-token":G(21),")-token":G(22),"{-token":G(23),"}-token":G(24)},iy={string:G(5),ident:G(1),percentage:Ye(Zf,Gf),zero:Ou(),number:Ye(Qf,Eu),integer:Ye(ey,Eu),"custom-ident":Kf,"dashed-ident":Lu,"custom-property-name":Yf,"hex-color":Xf,"id-selector":qf,"an-plus-b":Da,urange:Wa,"declaration-value":$f,"any-value":Jf},oy=["length","angle","time","frequency","resolution","flex","decibel","semitones"];function ny(i){let{angle:e,decibel:t,frequency:o,flex:n,length:r,resolution:a,semitones:s,time:c}=i||{};return{dimension:Ye(yt(null),ft),angle:Ye(yt(e),ft),decibel:Ye(yt(t),ft),frequency:Ye(yt(o),ft),flex:Ye(yt(n),ft),length:Ye(Ou(yt(r)),ft),resolution:Ye(yt(a),ft),semitones:Ye(yt(s),ft),time:Ye(yt(c),ft)}}function ry(i){let e=new Set;for(let t of oy)if(Array.isArray(i[t]))for(let o of i[t])e.add(o.toLowerCase());return function(o){return o===null?0:o.type===9&&o.value==="%"||o.type===1&&e.has(o.value.toLowerCase())?1:0}}function Au(i){return{...ty,...iy,...ny(i),"attr-unit":ry(i)}}var ir={};_(ir,{angle:()=>sy,decibel:()=>uy,flex:()=>dy,frequency:()=>cy,length:()=>ay,resolution:()=>hy,semitones:()=>my,time:()=>ly});var ay=["cm","mm","q","in","pt","pc","px","em","rem","ex","rex","cap","rcap","ch","rch","ic","ric","lh","rlh","vw","svw","lvw","dvw","vh","svh","lvh","dvh","vi","svi","lvi","dvi","vb","svb","lvb","dvb","vmin","svmin","lvmin","dvmin","vmax","svmax","lvmax","dvmax","cqw","cqh","cqi","cqb","cqmin","cqmax"],sy=["deg","grad","rad","turn"],ly=["s","ms"],cy=["hz","khz"],hy=["dpi","dpcm","dppx","x"],dy=["fr"],uy=["db"],my=["st"];var ts={};_(ts,{SyntaxError:()=>or,generate:()=>ri,parse:()=>Gi,walk:()=>cr});function or(i,e,t){return Object.assign(oi("SyntaxError",i),{input:e,offset:t,rawMessage:i,message:i+`
  `+e+`
--`+new Array((t||e.length)+1).join("-")+"^"})}var py=9,gy=10,fy=12,yy=13,Sy=32,Mu=new Uint8Array(128).map((i,e)=>/[a-zA-Z0-9\-]/.test(String.fromCharCode(e))?1:0),nr=class{constructor(e){this.str=e,this.pos=0}charCodeAt(e){return e<this.str.length?this.str.charCodeAt(e):0}charCode(){return this.charCodeAt(this.pos)}isNameCharCode(e=this.charCode()){return e<128&&Mu[e]===1}nextCharCode(){return this.charCodeAt(this.pos+1)}nextNonWsCode(e){return this.charCodeAt(this.findWsEnd(e))}skipWs(){this.pos=this.findWsEnd(this.pos)}findWsEnd(e){for(;e<this.str.length;e++){let t=this.str.charCodeAt(e);if(t!==yy&&t!==gy&&t!==fy&&t!==Sy&&t!==py)break}return e}substringToPos(e){return this.str.substring(this.pos,this.pos=e)}eat(e){this.charCode()!==e&&this.error("Expect `"+String.fromCharCode(e)+"`"),this.pos++}peek(){return this.pos<this.str.length?this.str.charAt(this.pos++):""}error(e){throw new or(e,this.str,this.pos)}scanSpaces(){return this.substringToPos(this.findWsEnd(this.pos))}scanWord(){let e=this.pos;for(;e<this.str.length;e++){let t=this.str.charCodeAt(e);if(t>=128||Mu[t]===0)break}return this.pos===e&&this.error("Expect a keyword"),this.substringToPos(e)}scanNumber(){let e=this.pos;for(;e<this.str.length;e++){let t=this.str.charCodeAt(e);if(t<48||t>57)break}return this.pos===e&&this.error("Expect a number"),this.substringToPos(e)}scanString(){let e=this.str.indexOf("'",this.pos+1);return e===-1&&(this.pos=this.str.length,this.error("Expect an apostrophe")),this.substringToPos(e+1)}};var by=9,_y=10,vy=12,wy=13,xy=32,Bu=33,Ja=35,Nu=38,rr=39,ju=40,Gu=41,Vu=42,Za=43,Qa=44,Iu=45,es=60,qa=62,ar=63,ky=64,Co=91,ji=93,sr=123,Uu=124,$a=125,Du=8734,Hu={" ":1,"&&":2,"||":3,"|":4};function Wu(i){let e=null,t=null;return i.eat(sr),i.skipWs(),e=i.scanNumber(i),i.skipWs(),i.charCode()===Qa?(i.pos++,i.skipWs(),i.charCode()!==$a&&(t=i.scanNumber(i),i.skipWs())):t=e,i.eat($a),{min:Number(e),max:t?Number(t):0}}function Cy(i){let e=null,t=!1;switch(i.charCode()){case Vu:i.pos++,e={min:0,max:0};break;case Za:i.pos++,e={min:1,max:0};break;case ar:i.pos++,e={min:0,max:1};break;case Ja:i.pos++,t=!0,i.charCode()===sr?e=Wu(i):i.charCode()===ar?(i.pos++,e={min:0,max:0}):e={min:1,max:0};break;case sr:e=Wu(i);break;default:return null}return{type:"Multiplier",comma:t,min:e.min,max:e.max,term:null}}function St(i,e){let t=Cy(i);return t!==null?(t.term=e,i.charCode()===Ja&&i.charCodeAt(i.pos-1)===Za||i.charCode()===ar&&i.charCodeAt(i.pos-1)===$a?St(i,t):t):e}function Xa(i){let e=i.peek();return e===""?null:St(i,{type:"Token",value:e})}function Ry(i){let e;return i.eat(es),i.eat(rr),e=i.scanWord(),i.eat(rr),i.eat(qa),St(i,{type:"Property",name:e})}function Py(i){let e=null,t=null,o=1;return i.eat(Co),i.charCode()===Iu&&(i.peek(),o=-1),o==-1&&i.charCode()===Du?i.peek():(e=o*Number(i.scanNumber(i)),i.isNameCharCode()&&(e+=i.scanWord())),i.skipWs(),i.eat(Qa),i.skipWs(),i.charCode()===Du?i.peek():(o=1,i.charCode()===Iu&&(i.peek(),o=-1),t=o*Number(i.scanNumber(i)),i.isNameCharCode()&&(t+=i.scanWord())),i.eat(ji),{type:"Range",min:e,max:t}}function Ey(i){let e,t=null;if(i.eat(es),e=i.scanWord(),e==="boolean-expr"){i.eat(Co);let o=lr(i,ji);return i.eat(ji),i.eat(qa),St(i,{type:"Boolean",term:o.terms.length===1?o.terms[0]:o})}return i.charCode()===ju&&i.nextCharCode()===Gu&&(i.pos+=2,e+="()"),i.charCodeAt(i.findWsEnd(i.pos))===Co&&(i.skipWs(),t=Py(i)),i.eat(qa),St(i,{type:"Type",name:e,opts:t})}function Ty(i){let e=i.scanWord();return i.charCode()===ju?(i.pos++,{type:"Function",name:e}):St(i,{type:"Keyword",name:e})}function Fy(i,e){function t(n,r){return{type:"Group",terms:n,combinator:r,disallowEmpty:!1,explicit:!1}}let o;for(e=Object.keys(e).sort((n,r)=>Hu[n]-Hu[r]);e.length>0;){o=e.shift();let n=0,r=0;for(;n<i.length;n++){let a=i[n];a.type==="Combinator"&&(a.value===o?(r===-1&&(r=n-1),i.splice(n,1),n--):(r!==-1&&n-r>1&&(i.splice(r,n-r,t(i.slice(r,n),o)),n=r+1),r=-1))}r!==-1&&e.length&&i.splice(r,n-r,t(i.slice(r,n),o))}return o}function lr(i,e=-1){let t=Object.create(null),o=[],n=null,r=i.pos,a=!1;for(;i.charCode()!==e;){let s=a?lr(i,Gu):Ly(i);if(!s)break;if(s.type!=="Spaces"){if(a){if(s.terms.length===0){a=!1;continue}if(s.combinator===" "){for(;s.terms.length>1;)t[" "]=!0,o.push({type:"Combinator",value:" "},s.terms.shift());s=s.terms[0]}}s.type==="Combinator"?((n===null||n.type==="Combinator")&&(i.pos=r,i.error("Unexpected combinator")),t[s.value]=!0):n!==null&&n.type!=="Combinator"&&(t[" "]=!0,o.push({type:"Combinator",value:" "})),o.push(s),n=s,r=i.pos,a=s.type==="Function"}}return n!==null&&n.type==="Combinator"&&(i.pos-=r,i.error("Unexpected combinator")),{type:"Group",terms:o,combinator:Fy(o,t)||" ",disallowEmpty:!1,explicit:!1}}function zy(i){let e;return i.eat(Co),e=lr(i,ji),i.eat(ji),e.explicit=!0,i.charCode()===Bu&&(i.pos++,e.disallowEmpty=!0),e}function Ly(i){let e=i.charCode();switch(e){case ji:break;case Co:return St(i,zy(i));case es:return i.nextCharCode()===rr?Ry(i):Ey(i);case Uu:return{type:"Combinator",value:i.substringToPos(i.pos+(i.nextCharCode()===Uu?2:1))};case Nu:return i.pos++,i.eat(Nu),{type:"Combinator",value:"&&"};case Qa:return i.pos++,{type:"Comma"};case rr:return St(i,{type:"String",value:i.scanString()});case xy:case by:case _y:case wy:case vy:return{type:"Spaces",value:i.scanSpaces()};case ky:return e=i.nextCharCode(),i.isNameCharCode(e)?(i.pos++,{type:"AtKeyword",name:i.scanWord()}):Xa(i);case Vu:case Za:case ar:case Ja:case Bu:break;case sr:if(e=i.nextCharCode(),e<48||e>57)return Xa(i);break;default:return i.isNameCharCode(e)?Ty(i):Xa(i)}}function Gi(i){let e=new nr(i),t=lr(e);return e.pos!==i.length&&e.error("Unexpected input"),t.terms.length===1&&t.terms[0].type==="Group"?t.terms[0]:t}var Ro=function(){};function Ku(i){return typeof i=="function"?i:Ro}function cr(i,e,t){function o(a){switch(n.call(t,a),a.type){case"Group":a.terms.forEach(o);break;case"Multiplier":case"Boolean":o(a.term);break;case"Type":case"Property":case"Keyword":case"AtKeyword":case"Function":case"String":case"Token":case"Comma":break;default:throw new Error("Unknown type: "+a.type)}r.call(t,a)}let n=Ro,r=Ro;if(typeof e=="function"?n=e:e&&(n=Ku(e.enter),r=Ku(e.leave)),n===Ro&&r===Ro)throw new Error("Neither `enter` nor `leave` walker handler is set or both aren't a function");o(i,t)}var Oy={decorator(i){let e=[],t=null;return{...i,node(o){let n=t;t=o,i.node.call(this,o),t=n},emit(o,n,r){e.push({type:n,value:o,node:r?null:t})},result(){return e}}}};function Ay(i){let e=[];return Lt(i,(t,o,n)=>e.push({type:t,value:i.slice(o,n),node:null})),e}function Yu(i,e){return typeof i=="string"?Ay(i):e.generate(i,Oy)}var M={type:"Match"},D={type:"Mismatch"},hr={type:"DisallowEmpty"},My=40,Ny=41;function ve(i,e,t){return e===M&&t===D||i===M&&e===M&&t===M?i:(i.type==="If"&&i.else===D&&e===M&&(e=i.then,i=i.match),{type:"If",match:i,then:e,else:t})}function qu(i){return i.length>2&&i.charCodeAt(i.length-2)===My&&i.charCodeAt(i.length-1)===Ny}function Xu(i){return i.type==="Keyword"||i.type==="AtKeyword"||i.type==="Function"||i.type==="Type"&&qu(i.name)}function At(i,e=" ",t=!1){return{type:"Group",terms:i,combinator:e,disallowEmpty:!1,explicit:t}}function Po(i,e,t=new Set){if(!t.has(i))switch(t.add(i),i.type){case"If":i.match=Po(i.match,e,t),i.then=Po(i.then,e,t),i.else=Po(i.else,e,t);break;case"Type":return e[i.name]||i}return i}function is(i,e,t){switch(i){case" ":{let o=M;for(let n=e.length-1;n>=0;n--){let r=e[n];o=ve(r,o,D)}return o}case"|":{let o=D,n=null;for(let r=e.length-1;r>=0;r--){let a=e[r];if(Xu(a)&&(n===null&&r>0&&Xu(e[r-1])&&(n=Object.create(null),o=ve({type:"Enum",map:n},M,o)),n!==null)){let s=(qu(a.name)?a.name.slice(0,-1):a.name).toLowerCase();if(!(s in n)){n[s]=a;continue}}n=null,o=ve(a,M,o)}return o}case"&&":{if(e.length>5)return{type:"MatchOnce",terms:e,all:!0};let o=D;for(let n=e.length-1;n>=0;n--){let r=e[n],a;e.length>1?a=is(i,e.filter(function(s){return s!==r}),!1):a=M,o=ve(r,a,o)}return o}case"||":{if(e.length>5)return{type:"MatchOnce",terms:e,all:!1};let o=t?M:D;for(let n=e.length-1;n>=0;n--){let r=e[n],a;e.length>1?a=is(i,e.filter(function(s){return s!==r}),!0):a=M,o=ve(r,a,o)}return o}}}function Iy(i){let e=M,t=Vi(i.term);if(i.max===0)t=ve(t,hr,D),e=ve(t,null,D),e.then=ve(M,M,e),i.comma&&(e.then.else=ve({type:"Comma",syntax:i},e,D));else for(let o=i.min||1;o<=i.max;o++)i.comma&&e!==M&&(e=ve({type:"Comma",syntax:i},e,D)),e=ve(t,ve(M,M,e),D);if(i.min===0)e=ve(M,M,e);else for(let o=0;o<i.min-1;o++)i.comma&&e!==M&&(e=ve({type:"Comma",syntax:i},e,D)),e=ve(t,e,D);return e}function Vi(i){if(typeof i=="function")return{type:"Generic",fn:i};switch(i.type){case"Group":{let e=is(i.combinator,i.terms.map(Vi),!1);return i.disallowEmpty&&(e=ve(e,hr,D)),e}case"Multiplier":return Iy(i);case"Boolean":{let e=Vi(i.term),t=Vi(At([At([{type:"Keyword",name:"not"},{type:"Type",name:"!boolean-group"}]),At([{type:"Type",name:"!boolean-group"},At([{type:"Multiplier",comma:!1,min:0,max:0,term:At([{type:"Keyword",name:"and"},{type:"Type",name:"!boolean-group"}])},{type:"Multiplier",comma:!1,min:0,max:0,term:At([{type:"Keyword",name:"or"},{type:"Type",name:"!boolean-group"}])}],"|")])],"|")),o=Vi(At([{type:"Type",name:"!term"},At([{type:"Token",value:"("},{type:"Type",name:"!self"},{type:"Token",value:")"}]),{type:"Type",name:"general-enclosed"}],"|"));return Po(o,{"!term":e,"!self":t}),Po(t,{"!boolean-group":o}),t}case"Type":case"Property":return{type:i.type,name:i.name,syntax:i};case"Keyword":return{type:i.type,name:i.name.toLowerCase(),syntax:i};case"AtKeyword":return{type:i.type,name:"@"+i.name.toLowerCase(),syntax:i};case"Function":return{type:i.type,name:i.name.toLowerCase()+"(",syntax:i};case"String":return i.value.length===3?{type:"Token",value:i.value.charAt(1),syntax:i}:{type:i.type,value:i.value.substr(1,i.value.length-2).replace(/\\'/g,"'"),syntax:i};case"Token":return{type:i.type,value:i.value,syntax:i};case"Comma":return{type:i.type,syntax:i};default:throw new Error("Unknown node type:",i.type)}}function Eo(i,e){return typeof i=="string"&&(i=Gi(i)),{type:"MatchGraph",match:Vi(i),syntax:e||null,source:i}}var{hasOwnProperty:$u}=Object.prototype,Uy=0,Dy=1,ns=2,tm=3,Ju="Match",Hy="Mismatch",Wy="Maximum iteration number exceeded (please fill an issue on https://github.com/csstree/csstree/issues)",Zu=15e3,By=0;function jy(i){let e=null,t=null,o=i;for(;o!==null;)t=o.prev,o.prev=e,e=o,o=t;return e}function os(i,e){if(i.length!==e.length)return!1;for(let t=0;t<i.length;t++){let o=e.charCodeAt(t),n=i.charCodeAt(t);if(n>=65&&n<=90&&(n=n|32),n!==o)return!1}return!0}function Gy(i){return i.type!==9?!1:i.value!=="?"}function Qu(i){return i===null?!0:i.type===18||i.type===2||i.type===21||i.type===19||i.type===23||Gy(i)}function em(i){return i===null?!0:i.type===22||i.type===20||i.type===24||i.type===9&&i.value==="/"}function Vy(i,e,t){function o(){do w++,y=w<i.length?i[w]:null;while(y!==null&&(y.type===13||y.type===25))}function n(T){let Y=w+T;return Y<i.length?i[Y]:null}function r(T,Y){return{nextState:T,matchStack:C,syntaxStack:d,thenStack:u,tokenIndex:w,prev:Y}}function a(T){u={nextState:T,matchStack:C,syntaxStack:d,prev:u}}function s(T){m=r(T,m)}function c(){C={type:Dy,syntax:e.syntax,token:y,prev:C},o(),p=null,w>x&&(x=w)}function l(){d={syntax:e.syntax,opts:e.syntax.opts||d!==null&&d.opts||null,prev:d},C={type:ns,syntax:e.syntax,token:C.token,prev:C}}function h(){C.type===ns?C=C.prev:C={type:tm,syntax:d.syntax,token:C.token,prev:C},d=d.prev}let d=null,u=null,m=null,p=null,g=0,f=null,y=null,w=-1,x=0,C={type:Uy,syntax:null,token:null,prev:null};for(o();f===null&&++g<Zu;)switch(e.type){case"Match":if(u===null){if(y!==null&&(w!==i.length-1||y.value!=="\\0"&&y.value!=="\\9")){e=D;break}f=Ju;break}if(e=u.nextState,e===hr)if(u.matchStack===C){e=D;break}else e=M;for(;u.syntaxStack!==d;)h();u=u.prev;break;case"Mismatch":if(p!==null&&p!==!1)(m===null||w>m.tokenIndex)&&(m=p,p=!1);else if(m===null){f=Hy;break}e=m.nextState,u=m.thenStack,d=m.syntaxStack,C=m.matchStack,w=m.tokenIndex,y=w<i.length?i[w]:null,m=m.prev;break;case"MatchGraph":e=e.match;break;case"If":e.else!==D&&s(e.else),e.then!==M&&a(e.then),e=e.match;break;case"MatchOnce":e={type:"MatchOnceBuffer",syntax:e,index:0,mask:0};break;case"MatchOnceBuffer":{let W=e.syntax.terms;if(e.index===W.length){if(e.mask===0||e.syntax.all){e=D;break}e=M;break}if(e.mask===(1<<W.length)-1){e=M;break}for(;e.index<W.length;e.index++){let V=1<<e.index;if((e.mask&V)===0){s(e),a({type:"AddMatchOnce",syntax:e.syntax,mask:e.mask|V}),e=W[e.index++];break}}break}case"AddMatchOnce":e={type:"MatchOnceBuffer",syntax:e.syntax,index:0,mask:e.mask};break;case"Enum":if(y!==null){let W=y.value.toLowerCase();if(W.indexOf("\\")!==-1&&(W=W.replace(/\\[09].*$/,"")),$u.call(e.map,W)){e=e.map[W];break}}e=D;break;case"Generic":{let W=d!==null?d.opts:null,V=w+Math.floor(e.fn(y,n,W));if(!isNaN(V)&&V>w){for(;w<V;)c();e=M}else e=D;break}case"Type":case"Property":{let W=e.type==="Type"?"types":"properties",V=$u.call(t,W)?t[W][e.name]:null;if(!V||!V.match)throw new Error("Bad syntax reference: "+(e.type==="Type"?"<"+e.name+">":"<'"+e.name+"'>"));if(p!==!1&&y!==null&&e.type==="Type"&&(e.name==="custom-ident"&&y.type===1||e.name==="length"&&y.value==="0")){p===null&&(p=r(e,m)),e=D;break}l(),e=V.matchRef||V.match;break}case"Keyword":{let W=e.name;if(y!==null){let V=y.value;if(V.indexOf("\\")!==-1&&(V=V.replace(/\\[09].*$/,"")),os(V,W)){c(),e=M;break}}e=D;break}case"AtKeyword":case"Function":if(y!==null&&os(y.value,e.name)){c(),e=M;break}e=D;break;case"Token":if(y!==null&&y.value===e.value){c(),e=M;break}e=D;break;case"Comma":y!==null&&y.type===18?Qu(C.token)?e=D:(c(),e=em(y)?D:M):e=Qu(C.token)||em(y)?M:D;break;case"String":let T="",Y=w;for(;Y<i.length&&T.length<e.value.length;Y++)T+=i[Y].value;if(os(T,e.value)){for(;w<Y;)c();e=M}else e=D;break;default:throw new Error("Unknown node type: "+e.type)}switch(By+=g,f){case null:console.warn("[csstree-match] BREAK after "+Zu+" iterations"),f=Wy,C=null;break;case Ju:for(;d!==null;)h();break;default:C=null}return{tokens:i,reason:f,iterations:g,match:C,longestMatch:x}}function rs(i,e,t){let o=Vy(i,e,t||{});if(o.match===null)return o;let n=o.match,r=o.match={syntax:e.syntax||null,match:[]},a=[r];for(n=jy(n).prev;n!==null;){switch(n.type){case ns:r.match.push(r={syntax:n.syntax,match:[]}),a.push(r);break;case tm:a.pop(),r=a[a.length-1];break;default:r.match.push({syntax:n.syntax||null,token:n.token.value,node:n.token.node})}n=n.prev}return o}var ss={};_(ss,{getTrace:()=>im,isKeyword:()=>Xy,isProperty:()=>Yy,isType:()=>Ky});function im(i){function e(n){return n===null?!1:n.type==="Type"||n.type==="Property"||n.type==="Keyword"}function t(n){if(Array.isArray(n.match)){for(let r=0;r<n.match.length;r++)if(t(n.match[r]))return e(n.syntax)&&o.unshift(n.syntax),!0}else if(n.node===i)return o=e(n.syntax)?[n.syntax]:[],!0;return!1}let o=null;return this.matched!==null&&t(this.matched),o}function Ky(i,e){return as(this,i,t=>t.type==="Type"&&t.name===e)}function Yy(i,e){return as(this,i,t=>t.type==="Property"&&t.name===e)}function Xy(i){return as(this,i,e=>e.type==="Keyword")}function as(i,e,t){let o=im.call(i,e);return o===null?!1:o.some(t)}function om(i){return"node"in i?i.node:om(i.match[0])}function nm(i){return"node"in i?i.node:nm(i.match[i.match.length-1])}function ls(i,e,t,o,n){function r(s){if(s.syntax!==null&&s.syntax.type===o&&s.syntax.name===n){let c=om(s),l=nm(s);i.syntax.walk(e,function(h,d,u){if(h===c){let m=new pe;do{if(m.appendData(d.data),d.data===l)break;d=d.next}while(d!==null);a.push({parent:u,nodes:m})}})}Array.isArray(s.match)&&s.match.forEach(r)}let a=[];return t.matched!==null&&r(t.matched),a}var{hasOwnProperty:To}=Object.prototype;function cs(i){return typeof i=="number"&&isFinite(i)&&Math.floor(i)===i&&i>=0}function rm(i){return!!i&&cs(i.offset)&&cs(i.line)&&cs(i.column)}function qy(i,e){return function(o,n){if(!o||o.constructor!==Object)return n(o,"Type of node should be an Object");for(let r in o){let a=!0;if(To.call(o,r)!==!1){if(r==="type")o.type!==i&&n(o,"Wrong node type `"+o.type+"`, expected `"+i+"`");else if(r==="loc"){if(o.loc===null)continue;if(o.loc&&o.loc.constructor===Object)if(typeof o.loc.source!="string")r+=".source";else if(!rm(o.loc.start))r+=".start";else if(!rm(o.loc.end))r+=".end";else continue;a=!1}else if(e.hasOwnProperty(r)){a=!1;for(let s=0;!a&&s<e[r].length;s++){let c=e[r][s];switch(c){case String:a=typeof o[r]=="string";break;case Boolean:a=typeof o[r]=="boolean";break;case null:a=o[r]===null;break;default:typeof c=="string"?a=o[r]&&o[r].type===c:Array.isArray(c)&&(a=o[r]instanceof pe)}}}else n(o,"Unknown field `"+r+"` for "+i+" node type");a||n(o,"Bad value for `"+i+"."+r+"`")}}for(let r in e)To.call(e,r)&&To.call(o,r)===!1&&n(o,"Field `"+i+"."+r+"` is missed")}}function am(i,e){let t=[];for(let o=0;o<i.length;o++){let n=i[o];if(n===String||n===Boolean)t.push(n.name.toLowerCase());else if(n===null)t.push("null");else if(typeof n=="string")t.push(n);else if(Array.isArray(n))t.push("List<"+(am(n,e)||"any")+">");else throw new Error("Wrong value `"+n+"` in `"+e+"` structure definition")}return t.join(" | ")}function $y(i,e){let t=e.structure,o={type:String,loc:!0},n={type:'"'+i+'"'};for(let r in t){if(To.call(t,r)===!1)continue;let a=o[r]=Array.isArray(t[r])?t[r].slice():[t[r]];n[r]=am(a,i+"."+r)}return{docs:n,check:qy(i,o)}}function sm(i){let e={};if(i.node){for(let t in i.node)if(To.call(i.node,t)){let o=i.node[t];if(o.structure)e[t]=$y(t,o);else throw new Error("Missed `structure` field in `"+t+"` node type definition")}}return e}function hs(i,e,t){let o={};for(let n in i)i[n].syntax&&(o[n]=t?i[n].syntax:ri(i[n].syntax,{compact:e}));return o}function Jy(i,e,t){let o={};for(let[n,r]of Object.entries(i))o[n]={prelude:r.prelude&&(t?r.prelude.syntax:ri(r.prelude.syntax,{compact:e})),descriptors:r.descriptors&&hs(r.descriptors,e,t)};return o}function Zy(i){for(let e=0;e<i.length;e++)if(i[e].value.toLowerCase()==="var(")return!0;return!1}function Qy(i){let e=i.terms[0];return i.explicit===!1&&i.terms.length===1&&e.type==="Multiplier"&&e.comma===!0}function Qe(i,e,t){return{matched:i,iterations:t,error:e,...ss}}function Ki(i,e,t,o){let n=Yu(t,i.syntax),r;return Zy(n)?Qe(null,new Error("Matching for a tree with var() is not supported")):(o&&(r=rs(n,i.cssWideKeywordsSyntax,i)),(!o||!r.match)&&(r=rs(n,e.match,i),!r.match)?Qe(null,new Cu(r.reason,e.syntax,t,r),r.iterations):Qe(r.match,null,r.iterations))}var ai=class{constructor(e,t,o){if(this.cssWideKeywords=Wi,this.syntax=t,this.generic=!1,this.units={...ir},this.atrules=Object.create(null),this.properties=Object.create(null),this.types=Object.create(null),this.structure=o||sm(e),e){if(e.cssWideKeywords&&(this.cssWideKeywords=e.cssWideKeywords),e.units)for(let n of Object.keys(ir))Array.isArray(e.units[n])&&(this.units[n]=e.units[n]);if(e.types)for(let[n,r]of Object.entries(e.types))this.addType_(n,r);if(e.generic){this.generic=!0;for(let[n,r]of Object.entries(Au(this.units)))this.addType_(n,r)}if(e.atrules)for(let[n,r]of Object.entries(e.atrules))this.addAtrule_(n,r);if(e.properties)for(let[n,r]of Object.entries(e.properties))this.addProperty_(n,r)}this.cssWideKeywordsSyntax=Eo(this.cssWideKeywords.join(" |  "))}checkStructure(e){function t(r,a){n.push({node:r,message:a})}let o=this.structure,n=[];return this.syntax.walk(e,function(r){o.hasOwnProperty(r.type)?o[r.type].check(r,t):t(r,"Unknown node type `"+r.type+"`")}),n.length?n:!1}createDescriptor(e,t,o,n=null){let r={type:t,name:o},a={type:t,name:o,parent:n,serializable:typeof e=="string"||e&&typeof e.type=="string",syntax:null,match:null,matchRef:null};return typeof e=="function"?a.match=Eo(e,r):(typeof e=="string"?Object.defineProperty(a,"syntax",{get(){return Object.defineProperty(a,"syntax",{value:Gi(e)}),a.syntax}}):a.syntax=e,Object.defineProperty(a,"match",{get(){return Object.defineProperty(a,"match",{value:Eo(a.syntax,r)}),a.match}}),t==="Property"&&Object.defineProperty(a,"matchRef",{get(){let s=a.syntax,c=Qy(s)?Eo({...s,terms:[s.terms[0].term]},r):null;return Object.defineProperty(a,"matchRef",{value:c}),c}})),a}addAtrule_(e,t){t&&(this.atrules[e]={type:"Atrule",name:e,prelude:t.prelude?this.createDescriptor(t.prelude,"AtrulePrelude",e):null,descriptors:t.descriptors?Object.keys(t.descriptors).reduce((o,n)=>(o[n]=this.createDescriptor(t.descriptors[n],"AtruleDescriptor",n,e),o),Object.create(null)):null})}addProperty_(e,t){t&&(this.properties[e]=this.createDescriptor(t,"Property",e))}addType_(e,t){t&&(this.types[e]=this.createDescriptor(t,"Type",e))}checkAtruleName(e){if(!this.getAtrule(e))return new Di("Unknown at-rule","@"+e)}checkAtrulePrelude(e,t){let o=this.checkAtruleName(e);if(o)return o;let n=this.getAtrule(e);if(!n.prelude&&t)return new SyntaxError("At-rule `@"+e+"` should not contain a prelude");if(n.prelude&&!t&&!Ki(this,n.prelude,"",!1).matched)return new SyntaxError("At-rule `@"+e+"` should contain a prelude")}checkAtruleDescriptorName(e,t){let o=this.checkAtruleName(e);if(o)return o;let n=this.getAtrule(e),r=_o(t);if(!n.descriptors)return new SyntaxError("At-rule `@"+e+"` has no known descriptors");if(!n.descriptors[r.name]&&!n.descriptors[r.basename])return new Di("Unknown at-rule descriptor",t)}checkPropertyName(e){if(!this.getProperty(e))return new Di("Unknown property",e)}matchAtrulePrelude(e,t){let o=this.checkAtrulePrelude(e,t);if(o)return Qe(null,o);let n=this.getAtrule(e);return n.prelude?Ki(this,n.prelude,t||"",!1):Qe(null,null)}matchAtruleDescriptor(e,t,o){let n=this.checkAtruleDescriptorName(e,t);if(n)return Qe(null,n);let r=this.getAtrule(e),a=_o(t);return Ki(this,r.descriptors[a.name]||r.descriptors[a.basename],o,!1)}matchDeclaration(e){return e.type!=="Declaration"?Qe(null,new Error("Not a Declaration node")):this.matchProperty(e.property,e.value)}matchProperty(e,t){if(Qn(e).custom)return Qe(null,new Error("Lexer matching doesn't applicable for custom properties"));let o=this.checkPropertyName(e);return o?Qe(null,o):Ki(this,this.getProperty(e),t,!0)}matchType(e,t){let o=this.getType(e);return o?Ki(this,o,t,!1):Qe(null,new Di("Unknown type",e))}match(e,t){return typeof e!="string"&&(!e||!e.type)?Qe(null,new Di("Bad syntax")):((typeof e=="string"||!e.match)&&(e=this.createDescriptor(e,"Type","anonymous")),Ki(this,e,t,!1))}findValueFragments(e,t,o,n){return ls(this,t,this.matchProperty(e,t),o,n)}findDeclarationValueFragments(e,t,o){return ls(this,e.value,this.matchDeclaration(e),t,o)}findAllFragments(e,t,o){let n=[];return this.syntax.walk(e,{visit:"Declaration",enter:r=>{n.push.apply(n,this.findDeclarationValueFragments(r,t,o))}}),n}getAtrule(e,t=!0){let o=_o(e);return(o.vendor&&t?this.atrules[o.name]||this.atrules[o.basename]:this.atrules[o.name])||null}getAtrulePrelude(e,t=!0){let o=this.getAtrule(e,t);return o&&o.prelude||null}getAtruleDescriptor(e,t){return this.atrules.hasOwnProperty(e)&&this.atrules.declarators&&this.atrules[e].declarators[t]||null}getProperty(e,t=!0){let o=Qn(e);return(o.vendor&&t?this.properties[o.name]||this.properties[o.basename]:this.properties[o.name])||null}getType(e){return hasOwnProperty.call(this.types,e)?this.types[e]:null}validate(){function e(c,l){return l?`<${c}>`:`<'${c}'>`}function t(c,l,h,d){if(h.has(l))return h.get(l);h.set(l,!1),d.syntax!==null&&cr(d.syntax,function(u){if(u.type!=="Type"&&u.type!=="Property")return;let m=u.type==="Type"?c.types:c.properties,p=u.type==="Type"?n:r;hasOwnProperty.call(m,u.name)?t(c,u.name,p,m[u.name])&&(o.push(`${e(l,h===n)} used broken syntax definition ${e(u.name,u.type==="Type")}`),h.set(l,!0)):(o.push(`${e(l,h===n)} used missed syntax definition ${e(u.name,u.type==="Type")}`),h.set(l,!0))},this)}let o=[],n=new Map,r=new Map;for(let c in this.types)t(this,c,n,this.types[c]);for(let c in this.properties)t(this,c,r,this.properties[c]);let a=[...n.keys()].filter(c=>n.get(c)),s=[...r.keys()].filter(c=>r.get(c));return a.length||s.length?{errors:o,types:a,properties:s}:null}dump(e,t){return{generic:this.generic,cssWideKeywords:this.cssWideKeywords,units:this.units,types:hs(this.types,!t,e),properties:hs(this.properties,!t,e),atrules:Jy(this.atrules,!t,e)}}toString(){return JSON.stringify(this.dump())}};function ds(i,e){return typeof e=="string"&&/^\s*\|/.test(e)?typeof i=="string"?i+e:e.replace(/^\s*\|\s*/,""):e||null}function eS(i,e){let t=Object.create(null);for(let o of Object.keys(i))e.includes(o)&&(t[o]=i[o]);return t}function us(i,e,t){let o={...i};for(let[n,r]of Object.entries(e))o[n]={...o[n],...t?eS(r,t):r};return o}function Fo(i,e){let t={...i};for(let[o,n]of Object.entries(e))switch(o){case"generic":t[o]=!!n;break;case"cssWideKeywords":t[o]=i[o]?[...i[o],...n]:n||[];break;case"units":t[o]={...i[o]};for(let[r,a]of Object.entries(n))t[o][r]=Array.isArray(a)?a:[];break;case"atrules":t[o]={...i[o]};for(let[r,a]of Object.entries(n)){let s=t[o][r]||{},c=t[o][r]={prelude:s.prelude||null,descriptors:{...s.descriptors}};if(a){c.prelude=a.prelude?ds(c.prelude,a.prelude):c.prelude||null;for(let[l,h]of Object.entries(a.descriptors||{}))c.descriptors[l]=h?ds(c.descriptors[l],h):null;Object.keys(c.descriptors).length||(c.descriptors=null)}}break;case"types":case"properties":t[o]={...i[o]};for(let[r,a]of Object.entries(n))t[o][r]=ds(t[o][r],a);break;case"parseContext":t[o]={...i[o],...n};break;case"scope":case"features":t[o]=us(i[o],n);break;case"atrule":case"pseudo":t[o]=us(i[o],n,["parse"]);break;case"node":t[o]=us(i[o],n,["name","structure","parse","generate","walkContext"]);break}return t}function lm(i){let e=Kd(i),t=xu(i),o=yu(i),{fromPlainObject:n,toPlainObject:r}=Su(t),a={lexer:null,createLexer:s=>new ai(s,a,a.lexer.structure),tokenize:Lt,parse:e,generate:o,walk:t,find:t.find,findLast:t.findLast,findAll:t.findAll,fromPlainObject:n,toPlainObject:r,fork(s){let c=Fo({},i);return lm(typeof s=="function"?s(c):Fo(c,s))}};return a.lexer=new ai({generic:i.generic,cssWideKeywords:i.cssWideKeywords,units:i.units,types:i.types,atrules:i.atrules,properties:i.properties,node:i.node},a),a}var dr=i=>lm(Fo({},i));var cm={generic:!0,cssWideKeywords:["initial","inherit","unset","revert","revert-layer"],units:{angle:["deg","grad","rad","turn"],decibel:["db"],flex:["fr"],frequency:["hz","khz"],length:["cm","mm","q","in","pt","pc","px","em","rem","ex","rex","cap","rcap","ch","rch","ic","ric","lh","rlh","vw","svw","lvw","dvw","vh","svh","lvh","dvh","vi","svi","lvi","dvi","vb","svb","lvb","dvb","vmin","svmin","lvmin","dvmin","vmax","svmax","lvmax","dvmax","cqw","cqh","cqi","cqb","cqmin","cqmax"],resolution:["dpi","dpcm","dppx","x"],semitones:["st"],time:["s","ms"]},types:{"abs()":"abs( <calc-sum> )","absolute-size":"xx-small|x-small|small|medium|large|x-large|xx-large|xxx-large","acos()":"acos( <calc-sum> )","alpha-value":"<number>|<percentage>","an+b":"odd|even|<integer>|<n-dimension>|'+'? \u2020 n|-n|<ndashdigit-dimension>|'+'? \u2020 <ndashdigit-ident>|<dashndashdigit-ident>|<n-dimension> <signed-integer>|'+'? \u2020 n <signed-integer>|-n <signed-integer>|<ndash-dimension> <signless-integer>|'+'? \u2020 n- <signless-integer>|-n- <signless-integer>|<n-dimension> ['+'|'-'] <signless-integer>|'+'? \u2020 n ['+'|'-'] <signless-integer>|-n ['+'|'-'] <signless-integer>","anchor()":"anchor( <anchor-name>?&&<anchor-side> , <length-percentage>? )","anchor-name":"<dashed-ident>","anchor-side":"inside|outside|top|left|right|bottom|start|end|self-start|self-end|<percentage>|center","anchor-size":"width|height|block|inline|self-block|self-inline","anchor-size()":"anchor-size( [<anchor-name>||<anchor-size>]? , <length-percentage>? )","angle-percentage":"<angle>|<percentage>","angular-color-hint":"<angle-percentage>|<zero>","angular-color-stop":"<color> <color-stop-angle>?","angular-color-stop-list":"<angular-color-stop> , [<angular-color-hint>? , <angular-color-stop>]#?","animateable-feature":"scroll-position|contents|<custom-ident>","animation-action":"none|play|play-once|play-forwards|play-backwards|pause|reset|replay","asin()":"asin( <calc-sum> )","atan()":"atan( <calc-sum> )","atan2()":"atan2( <calc-sum> , <calc-sum> )",attachment:"scroll|fixed|local","attr()":"attr( <attr-name> <attr-type>? , <declaration-value>? )","attr-matcher":"['~'|'|'|'^'|'$'|'*']? '='","attr-modifier":"i|s","attr-type":"type( <syntax> )|raw-string|number|<attr-unit>","attribute-selector":"'[' <wq-name> ']'|'[' <wq-name> <attr-matcher> [<string-token>|<ident-token>] <attr-modifier>? ']'","auto-repeat":"repeat( [auto-fill|auto-fit] , [<line-names>? <fixed-size>]+ <line-names>? )","auto-track-list":"[<line-names>? [<fixed-size>|<fixed-repeat>]]* <line-names>? <auto-repeat> [<line-names>? [<fixed-size>|<fixed-repeat>]]* <line-names>?",axis:"block|inline|x|y","baseline-position":"[first|last]? baseline","basic-shape":"<inset()>|<xywh()>|<rect()>|<circle()>|<ellipse()>|<polygon()>|<path()>","basic-shape-rect":"<inset()>|<rect()>|<xywh()>","bg-clip":"<visual-box>|border-area|text","bg-image":"<image>|none","bg-layer":"<bg-image>||<bg-position> [/ <bg-size>]?||<repeat-style>||<attachment>||<visual-box>||<visual-box>","bg-position":"[[left|center|right|top|bottom|<length-percentage>]|[left|center|right|<length-percentage>] [top|center|bottom|<length-percentage>]|[center|[left|right] <length-percentage>?]&&[center|[top|bottom] <length-percentage>?]]","bg-size":"[<length-percentage [0,\u221E]>|auto]{1,2}|cover|contain","blend-mode":"normal|multiply|screen|overlay|darken|lighten|color-dodge|color-burn|hard-light|soft-light|difference|exclusion|hue|saturation|color|luminosity","blur()":"blur( <length>? )","brightness()":"brightness( [<number>|<percentage>]? )","calc()":"calc( <calc-sum> )","calc-constant":"e|pi|infinity|-infinity|NaN","calc-product":"<calc-value> ['*' <calc-value>|'/' <number>]*","calc-size()":"calc-size( <calc-size-basis> , <calc-sum> )","calc-size-basis":"<intrinsic-size-keyword>|<calc-size()>|any|<calc-sum>","calc-sum":"<calc-product> [['+'|'-'] <calc-product>]*","calc-value":"<number>|<dimension>|<percentage>|<calc-constant>|( <calc-sum> )","cf-final-image":"<image>|<color>","cf-mixing-image":"<percentage>?&&<image>","circle()":"circle( <radial-size>? [at <position>]? )","clamp()":"clamp( <calc-sum>#{3} )","class-selector":"'.' <ident-token>","clip-source":"<url>",color:"<color-base>|currentColor|<system-color>|<device-cmyk()>|<light-dark()>|<-non-standard-color>","color()":"color( <colorspace-params> [/ [<alpha-value>|none]]? )","color-base":"<hex-color>|<color-function>|<named-color>|<color-mix()>|transparent","color-function":"<rgb()>|<rgba()>|<hsl()>|<hsla()>|<hwb()>|<lab()>|<lch()>|<oklab()>|<oklch()>|<color()>","color-interpolation-method":"in [<rectangular-color-space>|<polar-color-space> <hue-interpolation-method>?|<custom-color-space>]","color-mix()":"color-mix( <color-interpolation-method> , [<color>&&<percentage [0,100]>?]#{2} )","color-stop":"<color-stop-length>|<color-stop-angle>","color-stop-angle":"[<angle-percentage>|<zero>]{1,2}","color-stop-length":"<length-percentage>{1,2}","color-stop-list":"<linear-color-stop> , [<linear-color-hint>? , <linear-color-stop>]#?","colorspace-params":"[<predefined-rgb-params>|<xyz-params>]",combinator:"'>'|'+'|'~'|['|' '|']","common-lig-values":"[common-ligatures|no-common-ligatures]","compat-auto":"searchfield|textarea|checkbox|radio|menulist|listbox|meter|progress-bar|button","compat-special":"textfield|menulist-button","complex-selector":"<complex-selector-unit> [<combinator>? <complex-selector-unit>]*","complex-selector-list":"<complex-selector>#","composite-style":"clear|copy|source-over|source-in|source-out|source-atop|destination-over|destination-in|destination-out|destination-atop|xor","compositing-operator":"add|subtract|intersect|exclude","compound-selector":"[<type-selector>? <subclass-selector>*]!","compound-selector-list":"<compound-selector>#","conic-gradient()":"conic-gradient( [<conic-gradient-syntax>] )","conic-gradient-syntax":"[[[from [<angle>|<zero>]]? [at <position>]?]||<color-interpolation-method>]? , <angular-color-stop-list>","container-condition":"not <query-in-parens>|<query-in-parens> [[and <query-in-parens>]*|[or <query-in-parens>]*]","container-name":"<custom-ident>","container-query":"not <query-in-parens>|<query-in-parens> [[and <query-in-parens>]*|[or <query-in-parens>]*]","content-distribution":"space-between|space-around|space-evenly|stretch","content-list":"[<string>|contents|<image>|<counter>|<quote>|<target>|<leader()>|<attr()>]+","content-position":"center|start|end|flex-start|flex-end","content-replacement":"<image>","contextual-alt-values":"[contextual|no-contextual]","contrast()":"contrast( [<number>|<percentage>]? )","coord-box":"content-box|padding-box|border-box|fill-box|stroke-box|view-box","corner-shape-value":"round|scoop|bevel|notch|square|squircle|<superellipse()>","cos()":"cos( <calc-sum> )",counter:"<counter()>|<counters()>","counter()":"counter( <counter-name> , <counter-style>? )","counter-name":"<custom-ident>","counter-style":"<counter-style-name>|symbols( )","counter-style-name":"<custom-ident>","counters()":"counters( <counter-name> , <string> , <counter-style>? )","cross-fade()":"cross-fade( <cf-mixing-image> , <cf-final-image>? )","cubic-bezier()":"cubic-bezier( [<number [0,1]> , <number>]#{2} )","cubic-bezier-easing-function":"ease|ease-in|ease-out|ease-in-out|cubic-bezier( <number [0,1]> , <number> , <number [0,1]> , <number> )","cursor-predefined":"auto|default|none|context-menu|help|pointer|progress|wait|cell|crosshair|text|vertical-text|alias|copy|move|no-drop|not-allowed|e-resize|n-resize|ne-resize|nw-resize|s-resize|se-resize|sw-resize|w-resize|ew-resize|ns-resize|nesw-resize|nwse-resize|col-resize|row-resize|all-scroll|zoom-in|zoom-out|grab|grabbing","custom-color-space":"<dashed-ident>","custom-params":"<dashed-ident> [<number>|<percentage>|none]+",dasharray:"[[<length-percentage>|<number>]+]#","dashndashdigit-ident":"<ident-token>","deprecated-system-color":"ActiveBorder|ActiveCaption|AppWorkspace|Background|ButtonHighlight|ButtonShadow|CaptionText|InactiveBorder|InactiveCaption|InactiveCaptionText|InfoBackground|InfoText|Menu|MenuText|Scrollbar|ThreeDDarkShadow|ThreeDFace|ThreeDHighlight|ThreeDLightShadow|ThreeDShadow|Window|WindowFrame|WindowText","discretionary-lig-values":"[discretionary-ligatures|no-discretionary-ligatures]","display-box":"contents|none","display-inside":"flow|flow-root|table|flex|grid|ruby","display-internal":"table-row-group|table-header-group|table-footer-group|table-row|table-cell|table-column-group|table-column|table-caption|ruby-base|ruby-text|ruby-base-container|ruby-text-container","display-legacy":"inline-block|inline-list-item|inline-table|inline-flex|inline-grid","display-listitem":"<display-outside>?&&[flow|flow-root]?&&list-item","display-outside":"block|inline|run-in","drop-shadow()":"drop-shadow( [<color>?&&<length>{2,3}] )","dynamic-range-limit-mix()":"dynamic-range-limit-mix( [<'dynamic-range-limit'>&&<percentage [0,100]>]#{2,} )","easing-function":"<linear-easing-function>|<cubic-bezier-easing-function>|<step-easing-function>","east-asian-variant-values":"[jis78|jis83|jis90|jis04|simplified|traditional]","east-asian-width-values":"[full-width|proportional-width]","element()":"element( <custom-ident> , [first|start|last|first-except]? )|element( <id-selector> )","ellipse()":"ellipse( <radial-size>? [at <position>]? )","env()":"env( <custom-ident> , <declaration-value>? )","exp()":"exp( <calc-sum> )","explicit-track-list":"[<line-names>? <track-size>]+ <line-names>?","family-name":"<string>|<custom-ident>+","feature-tag-value":"<string> [<integer>|on|off]?","feature-type":"@stylistic|@historical-forms|@styleset|@character-variant|@swash|@ornaments|@annotation","feature-value-block":"<feature-type> '{' <feature-value-declaration-list> '}'","feature-value-block-list":"<feature-value-block>+","feature-value-declaration":"<custom-ident> : <integer>+ ;","feature-value-declaration-list":"<feature-value-declaration>","feature-value-name":"<custom-ident>","filter-function":"<blur()>|<brightness()>|<contrast()>|<drop-shadow()>|<grayscale()>|<hue-rotate()>|<invert()>|<opacity()>|<saturate()>|<sepia()>","filter-value-list":"[<filter-function>|<url>]+","final-bg-layer":"<bg-image>||<bg-position> [/ <bg-size>]?||<repeat-style>||<attachment>||<visual-box>||<visual-box>||<'background-color'>","fit-content()":"fit-content( <length-percentage [0,\u221E]> )","fixed-breadth":"<length-percentage>","fixed-repeat":"repeat( [<integer [1,\u221E]>] , [<line-names>? <fixed-size>]+ <line-names>? )","fixed-size":"<fixed-breadth>|minmax( <fixed-breadth> , <track-breadth> )|minmax( <inflexible-breadth> , <fixed-breadth> )","font-stretch-absolute":"normal|ultra-condensed|extra-condensed|condensed|semi-condensed|semi-expanded|expanded|extra-expanded|ultra-expanded|<percentage>","font-variant-css2":"normal|small-caps","font-weight-absolute":"normal|bold|<number [1,1000]>","font-width-css3":"normal|ultra-condensed|extra-condensed|condensed|semi-condensed|semi-expanded|expanded|extra-expanded|ultra-expanded","form-control-identifier":"select","frequency-percentage":"<frequency>|<percentage>","generic-complete":"serif|sans-serif|system-ui|cursive|fantasy|math|monospace","general-enclosed":"[<function-token> <any-value>? )]|[( <any-value>? )]","generic-family":"<generic-script-specific>|<generic-complete>|<generic-incomplete>|<-non-standard-generic-family>","generic-incomplete":"ui-serif|ui-sans-serif|ui-monospace|ui-rounded","geometry-box":"<shape-box>|fill-box|stroke-box|view-box",gradient:"<linear-gradient()>|<repeating-linear-gradient()>|<radial-gradient()>|<repeating-radial-gradient()>|<conic-gradient()>|<repeating-conic-gradient()>|<-legacy-gradient>","grayscale()":"grayscale( [<number>|<percentage>]? )","grid-line":"auto|<custom-ident>|[<integer>&&<custom-ident>?]|[span&&[<integer>||<custom-ident>]]","historical-lig-values":"[historical-ligatures|no-historical-ligatures]","hsl()":"hsl( <hue> , <percentage> , <percentage> , <alpha-value>? )|hsl( [<hue>|none] [<percentage>|<number>|none] [<percentage>|<number>|none] [/ [<alpha-value>|none]]? )","hsla()":"hsla( <hue> , <percentage> , <percentage> , <alpha-value>? )|hsla( [<hue>|none] [<percentage>|<number>|none] [<percentage>|<number>|none] [/ [<alpha-value>|none]]? )",hue:"<number>|<angle>","hue-interpolation-method":"[shorter|longer|increasing|decreasing] hue","hue-rotate()":"hue-rotate( [<angle>|<zero>]? )","hwb()":"hwb( [<hue>|none] [<percentage>|<number>|none] [<percentage>|<number>|none] [/ [<alpha-value>|none]]? )","hypot()":"hypot( <calc-sum># )",image:"<url>|<image()>|<image-set()>|<element()>|<paint()>|<cross-fade()>|<gradient>","image()":"image( <image-tags>? [<image-src>? , <color>?]! )","image-set()":"image-set( <image-set-option># )","image-set-option":"[<image>|<string>] [<resolution>||type( <string> )]","image-src":"<url>|<string>","image-tags":"ltr|rtl","inflexible-breadth":"<length-percentage>|min-content|max-content|auto","inset()":"inset( <length-percentage>{1,4} [round <'border-radius'>]? )","invert()":"invert( [<number>|<percentage>]? )","keyframe-block":"<keyframe-selector># { <declaration-list> }","keyframe-selector":"from|to|<percentage [0,100]>|<timeline-range-name> <percentage>","keyframes-name":"<custom-ident>|<string>","lab()":"lab( [<percentage>|<number>|none] [<percentage>|<number>|none] [<percentage>|<number>|none] [/ [<alpha-value>|none]]? )","layer()":"layer( <layer-name> )","layer-name":"<ident> ['.' <ident>]*","lch()":"lch( [<percentage>|<number>|none] [<percentage>|<number>|none] [<hue>|none] [/ [<alpha-value>|none]]? )","leader()":"leader( <leader-type> )","leader-type":"dotted|solid|space|<string>","length-percentage":"<length>|<percentage>","light-dark()":"light-dark( <color> , <color> )","line-name-list":"[<line-names>|<name-repeat>]+","line-names":"'[' <custom-ident>* ']'","line-style":"none|hidden|dotted|dashed|solid|double|groove|ridge|inset|outset","line-width":"<length>|thin|medium|thick","linear()":"linear( [<number>&&<percentage>{0,2}]# )","linear-color-hint":"<length-percentage>","linear-color-stop":"<color> <color-stop-length>?","linear-easing-function":"linear|<linear()>","linear-gradient()":"linear-gradient( [<linear-gradient-syntax>] )","linear-gradient-syntax":"[[<angle>|<zero>|to <side-or-corner>]||<color-interpolation-method>]? , <color-stop-list>","log()":"log( <calc-sum> , <calc-sum>? )","mask-layer":"<mask-reference>||<position> [/ <bg-size>]?||<repeat-style>||<geometry-box>||[<geometry-box>|no-clip]||<compositing-operator>||<masking-mode>","mask-position":"[<length-percentage>|left|center|right] [<length-percentage>|top|center|bottom]?","mask-reference":"none|<image>|<mask-source>","mask-source":"<url>","masking-mode":"alpha|luminance|match-source","matrix()":"matrix( <number>#{6} )","matrix3d()":"matrix3d( <number>#{16} )","max()":"max( <calc-sum># )","media-and":"<media-in-parens> [and <media-in-parens>]+","media-condition":"<media-not>|<media-and>|<media-or>|<media-in-parens>","media-condition-without-or":"<media-not>|<media-and>|<media-in-parens>","media-feature":"( [<mf-plain>|<mf-boolean>|<mf-range>] )","media-in-parens":"( <media-condition> )|<media-feature>|<general-enclosed>","media-not":"not <media-in-parens>","media-or":"<media-in-parens> [or <media-in-parens>]+","media-query":"<media-condition>|[not|only]? <media-type> [and <media-condition-without-or>]?","media-query-list":"<media-query>#","media-type":"<ident>","mf-boolean":"<mf-name>","mf-name":"<ident>","mf-plain":"<mf-name> : <mf-value>","mf-range":"<mf-name> ['<'|'>']? '='? <mf-value>|<mf-value> ['<'|'>']? '='? <mf-name>|<mf-value> '<' '='? <mf-name> '<' '='? <mf-value>|<mf-value> '>' '='? <mf-name> '>' '='? <mf-value>","mf-value":"<number>|<dimension>|<ident>|<ratio>","min()":"min( <calc-sum># )","minmax()":"minmax( [<length-percentage>|min-content|max-content|auto] , [<length-percentage>|<flex>|min-content|max-content|auto] )","mod()":"mod( <calc-sum> , <calc-sum> )","n-dimension":"<dimension-token>","name-repeat":"repeat( [<integer [1,\u221E]>|auto-fill] , <line-names>+ )","named-color":"aliceblue|antiquewhite|aqua|aquamarine|azure|beige|bisque|black|blanchedalmond|blue|blueviolet|brown|burlywood|cadetblue|chartreuse|chocolate|coral|cornflowerblue|cornsilk|crimson|cyan|darkblue|darkcyan|darkgoldenrod|darkgray|darkgreen|darkgrey|darkkhaki|darkmagenta|darkolivegreen|darkorange|darkorchid|darkred|darksalmon|darkseagreen|darkslateblue|darkslategray|darkslategrey|darkturquoise|darkviolet|deeppink|deepskyblue|dimgray|dimgrey|dodgerblue|firebrick|floralwhite|forestgreen|fuchsia|gainsboro|ghostwhite|gold|goldenrod|gray|green|greenyellow|grey|honeydew|hotpink|indianred|indigo|ivory|khaki|lavender|lavenderblush|lawngreen|lemonchiffon|lightblue|lightcoral|lightcyan|lightgoldenrodyellow|lightgray|lightgreen|lightgrey|lightpink|lightsalmon|lightseagreen|lightskyblue|lightslategray|lightslategrey|lightsteelblue|lightyellow|lime|limegreen|linen|magenta|maroon|mediumaquamarine|mediumblue|mediumorchid|mediumpurple|mediumseagreen|mediumslateblue|mediumspringgreen|mediumturquoise|mediumvioletred|midnightblue|mintcream|mistyrose|moccasin|navajowhite|navy|oldlace|olive|olivedrab|orange|orangered|orchid|palegoldenrod|palegreen|paleturquoise|palevioletred|papayawhip|peachpuff|peru|pink|plum|powderblue|purple|rebeccapurple|red|rosybrown|royalblue|saddlebrown|salmon|sandybrown|seagreen|seashell|sienna|silver|skyblue|slateblue|slategray|slategrey|snow|springgreen|steelblue|tan|teal|thistle|tomato|turquoise|violet|wheat|white|whitesmoke|yellow|yellowgreen","namespace-prefix":"<ident>","ndash-dimension":"<dimension-token>","ndashdigit-dimension":"<dimension-token>","ndashdigit-ident":"<ident-token>","ns-prefix":"[<ident-token>|'*']? '|'","number-percentage":"<number>|<percentage>","numeric-figure-values":"[lining-nums|oldstyle-nums]","numeric-fraction-values":"[diagonal-fractions|stacked-fractions]","numeric-spacing-values":"[proportional-nums|tabular-nums]","offset-path":"<ray()>|<url>|<basic-shape>","oklab()":"oklab( [<percentage>|<number>|none] [<percentage>|<number>|none] [<percentage>|<number>|none] [/ [<alpha-value>|none]]? )","oklch()":"oklch( [<percentage>|<number>|none] [<percentage>|<number>|none] [<hue>|none] [/ [<alpha-value>|none]]? )","opacity()":"opacity( [<number>|<percentage>]? )","opacity-value":"<number>|<percentage>","outline-line-style":"none|dotted|dashed|solid|double|groove|ridge|inset|outset","outline-radius":"<length>|<percentage>","overflow-position":"unsafe|safe","page-body":"<declaration>? [; <page-body>]?|<page-margin-box> <page-body>","page-margin-box":"<page-margin-box-type> '{' <declaration-list> '}'","page-margin-box-type":"@top-left-corner|@top-left|@top-center|@top-right|@top-right-corner|@bottom-left-corner|@bottom-left|@bottom-center|@bottom-right|@bottom-right-corner|@left-top|@left-middle|@left-bottom|@right-top|@right-middle|@right-bottom","page-selector":"<pseudo-page>+|<ident> <pseudo-page>*","page-selector-list":"[<page-selector>#]?","page-size":"A5|A4|A3|B5|B4|JIS-B5|JIS-B4|letter|legal|ledger",paint:"none|<color>|<url> [none|<color>]?|context-fill|context-stroke","paint()":"paint( <ident> , <declaration-value>? )","paint-box":"<visual-box>|fill-box|stroke-box","palette-identifier":"<dashed-ident>","palette-mix()":"palette-mix( <color-interpolation-method> , [[normal|light|dark|<palette-identifier>|<palette-mix()>]&&<percentage [0,100]>?]#{2} )","path()":"path( <'fill-rule'>? , <string> )","perspective()":"perspective( [<length [0,\u221E]>|none] )","polar-color-space":"hsl|hwb|lch|oklch","polygon()":"polygon( <'fill-rule'>? , [<length-percentage> <length-percentage>]# )",position:"[[left|center|right]||[top|center|bottom]|[left|center|right|<length-percentage>] [top|center|bottom|<length-percentage>]?|[[left|right] <length-percentage>]&&[[top|bottom] <length-percentage>]]","position-area":"[[left|center|right|span-left|span-right|x-start|x-end|span-x-start|span-x-end|x-self-start|x-self-end|span-x-self-start|span-x-self-end|span-all]||[top|center|bottom|span-top|span-bottom|y-start|y-end|span-y-start|span-y-end|y-self-start|y-self-end|span-y-self-start|span-y-self-end|span-all]|[block-start|center|block-end|span-block-start|span-block-end|span-all]||[inline-start|center|inline-end|span-inline-start|span-inline-end|span-all]|[self-block-start|center|self-block-end|span-self-block-start|span-self-block-end|span-all]||[self-inline-start|center|self-inline-end|span-self-inline-start|span-self-inline-end|span-all]|[start|center|end|span-start|span-end|span-all]{1,2}|[self-start|center|self-end|span-self-start|span-self-end|span-all]{1,2}]","pow()":"pow( <calc-sum> , <calc-sum> )","predefined-rgb":"srgb|srgb-linear|display-p3|display-p3-linear|a98-rgb|prophoto-rgb|rec2020","predefined-rgb-params":"<predefined-rgb> [<number>|<percentage>|none]{3}","pseudo-class-selector":"':' <ident-token>|':' <function-token> <any-value> ')'","pseudo-element-selector":"':' <pseudo-class-selector>|<legacy-pseudo-element-selector>","pseudo-page":": [left|right|first|blank]","query-in-parens":"( <container-condition> )|( <size-feature> )|style( <style-query> )|<general-enclosed>",quote:"open-quote|close-quote|no-open-quote|no-close-quote","radial-extent":"closest-corner|closest-side|farthest-corner|farthest-side","radial-gradient()":"radial-gradient( [<radial-gradient-syntax>] )","radial-gradient-syntax":"[[[<radial-shape>||<radial-size>]? [at <position>]?]||<color-interpolation-method>]? , <color-stop-list>","radial-shape":"circle|ellipse","radial-size":"<radial-extent>|<length [0,\u221E]>|<length-percentage [0,\u221E]>{2}",ratio:"<number [0,\u221E]> [/ <number [0,\u221E]>]?","ray()":"ray( <angle>&&<ray-size>?&&contain?&&[at <position>]? )","ray-size":"closest-side|closest-corner|farthest-side|farthest-corner|sides","rect()":"rect( [<length-percentage>|auto]{4} [round <'border-radius'>]? )","rectangular-color-space":"srgb|srgb-linear|display-p3|display-p3-linear|a98-rgb|prophoto-rgb|rec2020|lab|oklab|xyz|xyz-d50|xyz-d65","relative-selector":"<combinator>? <complex-selector>","relative-selector-list":"<relative-selector>#","relative-size":"larger|smaller","rem()":"rem( <calc-sum> , <calc-sum> )","repeat-style":"repeat-x|repeat-y|[repeat|space|round|no-repeat]{1,2}","repeating-conic-gradient()":"repeating-conic-gradient( [<conic-gradient-syntax>] )","repeating-linear-gradient()":"repeating-linear-gradient( [<linear-gradient-syntax>] )","repeating-radial-gradient()":"repeating-radial-gradient( [<radial-gradient-syntax>] )","reversed-counter-name":"reversed( <counter-name> )","rgb()":"rgb( <percentage>#{3} , <alpha-value>? )|rgb( <number>#{3} , <alpha-value>? )|rgb( [<number>|<percentage>|none]{3} [/ [<alpha-value>|none]]? )","rgba()":"rgba( <percentage>#{3} , <alpha-value>? )|rgba( <number>#{3} , <alpha-value>? )|rgba( [<number>|<percentage>|none]{3} [/ [<alpha-value>|none]]? )","rotate()":"rotate( [<angle>|<zero>] )","rotate3d()":"rotate3d( <number> , <number> , <number> , [<angle>|<zero>] )","rotateX()":"rotateX( [<angle>|<zero>] )","rotateY()":"rotateY( [<angle>|<zero>] )","rotateZ()":"rotateZ( [<angle>|<zero>] )","round()":"round( <rounding-strategy>? , <calc-sum> , <calc-sum> )","rounding-strategy":"nearest|up|down|to-zero","saturate()":"saturate( [<number>|<percentage>]? )","scale()":"scale( [<number>|<percentage>]#{1,2} )","scale3d()":"scale3d( [<number>|<percentage>]#{3} )","scaleX()":"scaleX( [<number>|<percentage>] )","scaleY()":"scaleY( [<number>|<percentage>] )","scaleZ()":"scaleZ( [<number>|<percentage>] )","scope-end":"<forgiving-selector-list>","scope-start":"<forgiving-selector-list>","scroll()":"scroll( [<scroller>||<axis>]? )",scroller:"root|nearest|self","scroll-state-feature":"<media-query-list>","scroll-state-in-parens":"( <scroll-state-query> )|( <scroll-state-feature> )|<general-enclosed>","scroll-state-query":"not <scroll-state-in-parens>|<scroll-state-in-parens> [[and <scroll-state-in-parens>]*|[or <scroll-state-in-parens>]*]|<scroll-state-feature>","selector-list":"<complex-selector-list>","self-position":"center|start|end|self-start|self-end|flex-start|flex-end","sepia()":"sepia( [<number>|<percentage>]? )",shadow:"inset?&&<length>{2,4}&&<color>?","shadow-t":"[<length>{2,3}&&<color>?]",shape:"rect( <top> , <right> , <bottom> , <left> )|rect( <top> <right> <bottom> <left> )","shape-box":"<visual-box>|margin-box","side-or-corner":"[left|right]||[top|bottom]","sign()":"sign( <calc-sum> )","signed-integer":"<number-token>","signless-integer":"<number-token>","sin()":"sin( <calc-sum> )","single-animation":"<'animation-duration'>||<easing-function>||<'animation-delay'>||<single-animation-iteration-count>||<single-animation-direction>||<single-animation-fill-mode>||<single-animation-play-state>||[none|<keyframes-name>]||<single-animation-timeline>","single-animation-composition":"replace|add|accumulate","single-animation-direction":"normal|reverse|alternate|alternate-reverse","single-animation-fill-mode":"none|forwards|backwards|both","single-animation-iteration-count":"infinite|<number>","single-animation-play-state":"running|paused","single-animation-timeline":"auto|none|<dashed-ident>|<scroll()>|<view()>","single-transition":"[none|<single-transition-property>]||<time>||<easing-function>||<time>||<transition-behavior-value>","single-transition-property":"all|<custom-ident>",size:"closest-side|farthest-side|closest-corner|farthest-corner|<length>|<length-percentage>{2}","size-feature":"<mf-plain>|<mf-boolean>|<mf-range>","skew()":"skew( [<angle>|<zero>] , [<angle>|<zero>]? )","skewX()":"skewX( [<angle>|<zero>] )","skewY()":"skewY( [<angle>|<zero>] )","sqrt()":"sqrt( <calc-sum> )","step-position":"jump-start|jump-end|jump-none|jump-both|start|end","step-easing-function":"step-start|step-end|<steps()>","steps()":"steps( <integer> , <step-position>? )","style-feature":"<declaration>","style-in-parens":"( <style-condition> )|( <style-feature> )|<general-enclosed>","style-query":"<style-condition>|<style-feature>","subclass-selector":"<id-selector>|<class-selector>|<attribute-selector>|<pseudo-class-selector>","superellipse()":"superellipse( [<number>|infinity|-infinity] )","supports-condition":"not <supports-in-parens>|<supports-in-parens> [and <supports-in-parens>]*|<supports-in-parens> [or <supports-in-parens>]*","supports-decl":"( <declaration> )","supports-feature":"<supports-decl>|<supports-selector-fn>","supports-in-parens":"( <supports-condition> )|<supports-feature>|<general-enclosed>","supports-selector-fn":"selector( <complex-selector> )",symbol:"<string>|<image>|<custom-ident>","symbols()":"symbols( <symbols-type>? [<string>|<image>]+ )","symbols-type":"cyclic|numeric|alphabetic|symbolic|fixed","system-color":"AccentColor|AccentColorText|ActiveText|ButtonBorder|ButtonFace|ButtonText|Canvas|CanvasText|Field|FieldText|GrayText|Highlight|HighlightText|LinkText|Mark|MarkText|SelectedItem|SelectedItemText|VisitedText","system-family-name":"caption|icon|menu|message-box|small-caption|status-bar","tan()":"tan( <calc-sum> )",target:"<target-counter()>|<target-counters()>|<target-text()>","target-counter()":"target-counter( [<string>|<url>] , <custom-ident> , <counter-style>? )","target-counters()":"target-counters( [<string>|<url>] , <custom-ident> , <string> , <counter-style>? )","target-text()":"target-text( [<string>|<url>] , [content|before|after|first-letter]? )","text-edge":"[text|cap|ex|ideographic|ideographic-ink] [text|alphabetic|ideographic|ideographic-ink]?","time-percentage":"<time>|<percentage>","timeline-range-name":"cover|contain|entry|exit|entry-crossing|exit-crossing","track-breadth":"<length-percentage>|<flex>|min-content|max-content|auto","track-list":"[<line-names>? [<track-size>|<track-repeat>]]+ <line-names>?","track-repeat":"repeat( [<integer [1,\u221E]>] , [<line-names>? <track-size>]+ <line-names>? )","track-size":"<track-breadth>|minmax( <inflexible-breadth> , <track-breadth> )|fit-content( <length-percentage> )","transform-function":"<matrix()>|<translate()>|<translateX()>|<translateY()>|<scale()>|<scaleX()>|<scaleY()>|<rotate()>|<skew()>|<skewX()>|<skewY()>|<matrix3d()>|<translate3d()>|<translateZ()>|<scale3d()>|<scaleZ()>|<rotate3d()>|<rotateX()>|<rotateY()>|<rotateZ()>|<perspective()>","transform-list":"<transform-function>+","transition-behavior-value":"normal|allow-discrete","translate()":"translate( <length-percentage> , <length-percentage>? )","translate3d()":"translate3d( <length-percentage> , <length-percentage> , <length> )","translateX()":"translateX( <length-percentage> )","translateY()":"translateY( <length-percentage> )","translateZ()":"translateZ( <length> )","try-size":"most-width|most-height|most-block-size|most-inline-size","try-tactic":"flip-block||flip-inline||flip-start","type-or-unit":"string|color|url|integer|number|length|angle|time|frequency|cap|ch|em|ex|ic|lh|rlh|rem|vb|vi|vw|vh|vmin|vmax|mm|Q|cm|in|pt|pc|px|deg|grad|rad|turn|ms|s|Hz|kHz|%","type-selector":"<wq-name>|<ns-prefix>? '*'","var()":"var( <custom-property-name> , <declaration-value>? )","view()":"view( [<axis>||<'view-timeline-inset'>]? )","viewport-length":"auto|<length-percentage>","visual-box":"content-box|padding-box|border-box","wq-name":"<ns-prefix>? <ident-token>","xywh()":"xywh( <length-percentage>{2} <length-percentage [0,\u221E]>{2} [round <'border-radius'>]? )",xyz:"xyz|xyz-d50|xyz-d65","xyz-params":"<xyz-space> [<number>|<percentage>|none]{3}","-legacy-gradient":"<-webkit-gradient()>|<-legacy-linear-gradient>|<-legacy-repeating-linear-gradient>|<-legacy-radial-gradient>|<-legacy-repeating-radial-gradient>","-legacy-linear-gradient":"-moz-linear-gradient( <-legacy-linear-gradient-arguments> )|-webkit-linear-gradient( <-legacy-linear-gradient-arguments> )|-o-linear-gradient( <-legacy-linear-gradient-arguments> )","-legacy-repeating-linear-gradient":"-moz-repeating-linear-gradient( <-legacy-linear-gradient-arguments> )|-webkit-repeating-linear-gradient( <-legacy-linear-gradient-arguments> )|-o-repeating-linear-gradient( <-legacy-linear-gradient-arguments> )","-legacy-linear-gradient-arguments":"[<angle>|<side-or-corner>]? , <color-stop-list>","-legacy-radial-gradient":"-moz-radial-gradient( <-legacy-radial-gradient-arguments> )|-webkit-radial-gradient( <-legacy-radial-gradient-arguments> )|-o-radial-gradient( <-legacy-radial-gradient-arguments> )","-legacy-repeating-radial-gradient":"-moz-repeating-radial-gradient( <-legacy-radial-gradient-arguments> )|-webkit-repeating-radial-gradient( <-legacy-radial-gradient-arguments> )|-o-repeating-radial-gradient( <-legacy-radial-gradient-arguments> )","-legacy-radial-gradient-arguments":"[<position> ,]? [[[<-legacy-radial-gradient-shape>||<-legacy-radial-gradient-size>]|[<length>|<percentage>]{2}] ,]? <color-stop-list>","-legacy-radial-gradient-size":"closest-side|closest-corner|farthest-side|farthest-corner|contain|cover","-legacy-radial-gradient-shape":"circle|ellipse","-non-standard-font":"-apple-system-body|-apple-system-headline|-apple-system-subheadline|-apple-system-caption1|-apple-system-caption2|-apple-system-footnote|-apple-system-short-body|-apple-system-short-headline|-apple-system-short-subheadline|-apple-system-short-caption1|-apple-system-short-footnote|-apple-system-tall-body","-non-standard-color":"-moz-ButtonDefault|-moz-ButtonHoverFace|-moz-ButtonHoverText|-moz-CellHighlight|-moz-CellHighlightText|-moz-Combobox|-moz-ComboboxText|-moz-Dialog|-moz-DialogText|-moz-dragtargetzone|-moz-EvenTreeRow|-moz-Field|-moz-FieldText|-moz-html-CellHighlight|-moz-html-CellHighlightText|-moz-mac-accentdarkestshadow|-moz-mac-accentdarkshadow|-moz-mac-accentface|-moz-mac-accentlightesthighlight|-moz-mac-accentlightshadow|-moz-mac-accentregularhighlight|-moz-mac-accentregularshadow|-moz-mac-chrome-active|-moz-mac-chrome-inactive|-moz-mac-focusring|-moz-mac-menuselect|-moz-mac-menushadow|-moz-mac-menutextselect|-moz-MenuHover|-moz-MenuHoverText|-moz-MenuBarText|-moz-MenuBarHoverText|-moz-nativehyperlinktext|-moz-OddTreeRow|-moz-win-communicationstext|-moz-win-mediatext|-moz-activehyperlinktext|-moz-default-background-color|-moz-default-color|-moz-hyperlinktext|-moz-visitedhyperlinktext|-webkit-activelink|-webkit-focus-ring-color|-webkit-link|-webkit-text","-non-standard-image-rendering":"optimize-contrast|-moz-crisp-edges|-o-crisp-edges|-webkit-optimize-contrast","-non-standard-overflow":"overlay|-moz-scrollbars-none|-moz-scrollbars-horizontal|-moz-scrollbars-vertical|-moz-hidden-unscrollable","-non-standard-size":"intrinsic|min-intrinsic|-webkit-fill-available|-webkit-fit-content|-webkit-min-content|-webkit-max-content|-moz-available|-moz-fit-content|-moz-min-content|-moz-max-content","-webkit-gradient()":"-webkit-gradient( <-webkit-gradient-type> , <-webkit-gradient-point> [, <-webkit-gradient-point>|, <-webkit-gradient-radius> , <-webkit-gradient-point>] [, <-webkit-gradient-radius>]? [, <-webkit-gradient-color-stop>]* )","-webkit-gradient-color-stop":"from( <color> )|color-stop( [<number-zero-one>|<percentage>] , <color> )|to( <color> )","-webkit-gradient-point":"[left|center|right|<length-percentage>] [top|center|bottom|<length-percentage>]","-webkit-gradient-radius":"<length>|<percentage>","-webkit-gradient-type":"linear|radial","-webkit-mask-box-repeat":"repeat|stretch|round","-ms-filter-function-list":"<-ms-filter-function>+","-ms-filter-function":"<-ms-filter-function-progid>|<-ms-filter-function-legacy>","-ms-filter-function-progid":"'progid:' [<ident-token> '.']* [<ident-token>|<function-token> <any-value>? )]","-ms-filter-function-legacy":"<ident-token>|<function-token> <any-value>? )",age:"child|young|old","attr-name":"<wq-name>","attr-fallback":"<any-value>",autospace:"no-autospace|[ideograph-alpha||ideograph-numeric||punctuation]||[insert|replace]",bottom:"<length>|auto","generic-voice":"[<age>? <gender> <integer>?]",gender:"male|female|neutral","generic-script-specific":"generic( kai )|generic( fangsong )|generic( nastaliq )","-non-standard-generic-family":"-apple-system|BlinkMacSystemFont","intrinsic-size-keyword":"min-content|max-content|fit-content",left:"<length>|auto","device-cmyk()":"<legacy-device-cmyk-syntax>|<modern-device-cmyk-syntax>","legacy-device-cmyk-syntax":"device-cmyk( <number>#{4} )","modern-device-cmyk-syntax":"device-cmyk( <cmyk-component>{4} [/ [<alpha-value>|none]]? )","cmyk-component":"<number>|<percentage>|none","color-space":"<rectangular-color-space>|<polar-color-space>|<custom-color-space>",right:"<length>|auto","forgiving-selector-list":"<complex-real-selector-list>","forgiving-relative-selector-list":"<relative-real-selector-list>","complex-real-selector-list":"<complex-real-selector>#","simple-selector-list":"<simple-selector>#","relative-real-selector-list":"<relative-real-selector>#","complex-selector-unit":"[<compound-selector>? <pseudo-compound-selector>*]!","complex-real-selector":"<compound-selector> [<combinator>? <compound-selector>]*","relative-real-selector":"<combinator>? <complex-real-selector>","pseudo-compound-selector":"<pseudo-element-selector> <pseudo-class-selector>*","simple-selector":"<type-selector>|<subclass-selector>","legacy-pseudo-element-selector":"':' [before|after|first-line|first-letter]","svg-length":"<percentage>|<length>|<number>","svg-writing-mode":"lr-tb|rl-tb|tb-rl|lr|rl|tb",top:"<length>|auto",x:"<number>",y:"<number>",declaration:"<ident-token> : <declaration-value>? ['!' important]?","declaration-list":"[<declaration>? ';']* <declaration>?",url:"url( <string> <url-modifier>* )|<url-token>","url-modifier":"<ident>|<function-token> <any-value> )","number-zero-one":"<number [0,1]>","number-one-or-greater":"<number [1,\u221E]>","xyz-space":"xyz|xyz-d50|xyz-d65","style-condition":"not <style-in-parens>|<style-in-parens> [[and <style-in-parens>]*|[or <style-in-parens>]*]","-non-standard-display":"-ms-inline-flexbox|-ms-grid|-ms-inline-grid|-webkit-flex|-webkit-inline-flex|-webkit-box|-webkit-inline-box|-moz-inline-stack|-moz-box|-moz-inline-box","inset-area":"[[left|center|right|span-left|span-right|x-start|x-end|span-x-start|span-x-end|x-self-start|x-self-end|span-x-self-start|span-x-self-end|span-all]||[top|center|bottom|span-top|span-bottom|y-start|y-end|span-y-start|span-y-end|y-self-start|y-self-end|span-y-self-start|span-y-self-end|span-all]|[block-start|center|block-end|span-block-start|span-block-end|span-all]||[inline-start|center|inline-end|span-inline-start|span-inline-end|span-all]|[self-block-start|self-block-end|span-self-block-start|span-self-block-end|span-all]||[self-inline-start|self-inline-end|span-self-inline-start|span-self-inline-end|span-all]|[start|center|end|span-start|span-end|span-all]{1,2}|[self-start|center|self-end|span-self-start|span-self-end|span-all]{1,2}]",syntax:"'*'|<syntax-component> [<syntax-combinator> <syntax-component>]*|<syntax-string>","syntax-component":"<syntax-single-component> <syntax-multiplier>?|'<' transform-list '>'","syntax-single-component":"'<' <syntax-type-name> '>'|<ident>","syntax-type-name":"angle|color|custom-ident|image|integer|length|length-percentage|number|percentage|resolution|string|time|url|transform-function","syntax-combinator":"'|'","syntax-multiplier":"'#'|'+'","syntax-string":"<string>"},properties:{"--*":"<declaration-value>","-ms-accelerator":"false|true","-ms-block-progression":"tb|rl|bt|lr","-ms-content-zoom-chaining":"none|chained","-ms-content-zoom-limit":"<'-ms-content-zoom-limit-min'> <'-ms-content-zoom-limit-max'>","-ms-content-zoom-limit-max":"<percentage>","-ms-content-zoom-limit-min":"<percentage>","-ms-content-zoom-snap":"<'-ms-content-zoom-snap-type'>||<'-ms-content-zoom-snap-points'>","-ms-content-zoom-snap-points":"snapInterval( <percentage> , <percentage> )|snapList( <percentage># )","-ms-content-zoom-snap-type":"none|proximity|mandatory","-ms-content-zooming":"none|zoom","-ms-filter":"<string>","-ms-flow-from":"[none|<custom-ident>]#","-ms-flow-into":"[none|<custom-ident>]#","-ms-grid-columns":"none|<track-list>|<auto-track-list>","-ms-grid-rows":"none|<track-list>|<auto-track-list>","-ms-high-contrast-adjust":"auto|none","-ms-hyphenate-limit-chars":"auto|<integer>{1,3}","-ms-hyphenate-limit-lines":"no-limit|<integer>","-ms-hyphenate-limit-zone":"<percentage>|<length>","-ms-ime-align":"auto|after","-ms-overflow-style":"auto|none|scrollbar|-ms-autohiding-scrollbar","-ms-scroll-chaining":"chained|none","-ms-scroll-limit":"<'-ms-scroll-limit-x-min'> <'-ms-scroll-limit-y-min'> <'-ms-scroll-limit-x-max'> <'-ms-scroll-limit-y-max'>","-ms-scroll-limit-x-max":"auto|<length>","-ms-scroll-limit-x-min":"<length>","-ms-scroll-limit-y-max":"auto|<length>","-ms-scroll-limit-y-min":"<length>","-ms-scroll-rails":"none|railed","-ms-scroll-snap-points-x":"snapInterval( <length-percentage> , <length-percentage> )|snapList( <length-percentage># )","-ms-scroll-snap-points-y":"snapInterval( <length-percentage> , <length-percentage> )|snapList( <length-percentage># )","-ms-scroll-snap-type":"none|proximity|mandatory","-ms-scroll-snap-x":"<'-ms-scroll-snap-type'> <'-ms-scroll-snap-points-x'>","-ms-scroll-snap-y":"<'-ms-scroll-snap-type'> <'-ms-scroll-snap-points-y'>","-ms-scroll-translation":"none|vertical-to-horizontal","-ms-scrollbar-3dlight-color":"<color>","-ms-scrollbar-arrow-color":"<color>","-ms-scrollbar-base-color":"<color>","-ms-scrollbar-darkshadow-color":"<color>","-ms-scrollbar-face-color":"<color>","-ms-scrollbar-highlight-color":"<color>","-ms-scrollbar-shadow-color":"<color>","-ms-scrollbar-track-color":"<color>","-ms-text-autospace":"none|ideograph-alpha|ideograph-numeric|ideograph-parenthesis|ideograph-space","-ms-touch-select":"grippers|none","-ms-user-select":"none|element|text","-ms-wrap-flow":"auto|both|start|end|maximum|clear","-ms-wrap-margin":"<length>","-ms-wrap-through":"wrap|none","-moz-appearance":"none|button|button-arrow-down|button-arrow-next|button-arrow-previous|button-arrow-up|button-bevel|button-focus|caret|checkbox|checkbox-container|checkbox-label|checkmenuitem|dualbutton|groupbox|listbox|listitem|menuarrow|menubar|menucheckbox|menuimage|menuitem|menuitemtext|menulist|menulist-button|menulist-text|menulist-textfield|menupopup|menuradio|menuseparator|meterbar|meterchunk|progressbar|progressbar-vertical|progresschunk|progresschunk-vertical|radio|radio-container|radio-label|radiomenuitem|range|range-thumb|resizer|resizerpanel|scale-horizontal|scalethumbend|scalethumb-horizontal|scalethumbstart|scalethumbtick|scalethumb-vertical|scale-vertical|scrollbarbutton-down|scrollbarbutton-left|scrollbarbutton-right|scrollbarbutton-up|scrollbarthumb-horizontal|scrollbarthumb-vertical|scrollbartrack-horizontal|scrollbartrack-vertical|searchfield|separator|sheet|spinner|spinner-downbutton|spinner-textfield|spinner-upbutton|splitter|statusbar|statusbarpanel|tab|tabpanel|tabpanels|tab-scroll-arrow-back|tab-scroll-arrow-forward|textfield|textfield-multiline|toolbar|toolbarbutton|toolbarbutton-dropdown|toolbargripper|toolbox|tooltip|treeheader|treeheadercell|treeheadersortarrow|treeitem|treeline|treetwisty|treetwistyopen|treeview|-moz-mac-unified-toolbar|-moz-win-borderless-glass|-moz-win-browsertabbar-toolbox|-moz-win-communicationstext|-moz-win-communications-toolbox|-moz-win-exclude-glass|-moz-win-glass|-moz-win-mediatext|-moz-win-media-toolbox|-moz-window-button-box|-moz-window-button-box-maximized|-moz-window-button-close|-moz-window-button-maximize|-moz-window-button-minimize|-moz-window-button-restore|-moz-window-frame-bottom|-moz-window-frame-left|-moz-window-frame-right|-moz-window-titlebar|-moz-window-titlebar-maximized","-moz-binding":"<url>|none","-moz-border-bottom-colors":"<color>+|none","-moz-border-left-colors":"<color>+|none","-moz-border-right-colors":"<color>+|none","-moz-border-top-colors":"<color>+|none","-moz-context-properties":"none|[fill|fill-opacity|stroke|stroke-opacity]#","-moz-float-edge":"border-box|content-box|margin-box|padding-box","-moz-force-broken-image-icon":"0|1","-moz-orient":"inline|block|horizontal|vertical","-moz-outline-radius":"<outline-radius>{1,4} [/ <outline-radius>{1,4}]?","-moz-outline-radius-bottomleft":"<outline-radius>","-moz-outline-radius-bottomright":"<outline-radius>","-moz-outline-radius-topleft":"<outline-radius>","-moz-outline-radius-topright":"<outline-radius>","-moz-stack-sizing":"ignore|stretch-to-fit","-moz-text-blink":"none|blink","-moz-user-focus":"ignore|normal|select-after|select-before|select-menu|select-same|select-all|none","-moz-user-input":"auto|none|enabled|disabled","-moz-user-modify":"read-only|read-write|write-only","-moz-window-dragging":"drag|no-drag","-moz-window-shadow":"default|menu|tooltip|sheet|none","-webkit-appearance":"none|button|button-bevel|caps-lock-indicator|caret|checkbox|default-button|inner-spin-button|listbox|listitem|media-controls-background|media-controls-fullscreen-background|media-current-time-display|media-enter-fullscreen-button|media-exit-fullscreen-button|media-fullscreen-button|media-mute-button|media-overlay-play-button|media-play-button|media-seek-back-button|media-seek-forward-button|media-slider|media-sliderthumb|media-time-remaining-display|media-toggle-closed-captions-button|media-volume-slider|media-volume-slider-container|media-volume-sliderthumb|menulist|menulist-button|menulist-text|menulist-textfield|meter|progress-bar|progress-bar-value|push-button|radio|scrollbarbutton-down|scrollbarbutton-left|scrollbarbutton-right|scrollbarbutton-up|scrollbargripper-horizontal|scrollbargripper-vertical|scrollbarthumb-horizontal|scrollbarthumb-vertical|scrollbartrack-horizontal|scrollbartrack-vertical|searchfield|searchfield-cancel-button|searchfield-decoration|searchfield-results-button|searchfield-results-decoration|slider-horizontal|slider-vertical|sliderthumb-horizontal|sliderthumb-vertical|square-button|textarea|textfield|-apple-pay-button","-webkit-border-before":"<'border-width'>||<'border-style'>||<color>","-webkit-border-before-color":"<color>","-webkit-border-before-style":"<'border-style'>","-webkit-border-before-width":"<'border-width'>","-webkit-box-reflect":"[above|below|right|left]? <length>? <image>?","-webkit-line-clamp":"none|<integer>","-webkit-mask":"[<mask-reference>||<position> [/ <bg-size>]?||<repeat-style>||[<visual-box>|border|padding|content|text]||[<visual-box>|border|padding|content]]#","-webkit-mask-attachment":"<attachment>#","-webkit-mask-clip":"[<coord-box>|no-clip|border|padding|content|text]#","-webkit-mask-composite":"<composite-style>#","-webkit-mask-image":"<mask-reference>#","-webkit-mask-origin":"[<coord-box>|border|padding|content]#","-webkit-mask-position":"<position>#","-webkit-mask-position-x":"[<length-percentage>|left|center|right]#","-webkit-mask-position-y":"[<length-percentage>|top|center|bottom]#","-webkit-mask-repeat":"<repeat-style>#","-webkit-mask-repeat-x":"repeat|no-repeat|space|round","-webkit-mask-repeat-y":"repeat|no-repeat|space|round","-webkit-mask-size":"<bg-size>#","-webkit-overflow-scrolling":"auto|touch","-webkit-tap-highlight-color":"<color>","-webkit-text-fill-color":"<color>","-webkit-text-stroke":"<length>||<color>","-webkit-text-stroke-color":"<color>","-webkit-text-stroke-width":"<length>","-webkit-touch-callout":"default|none","-webkit-user-modify":"read-only|read-write|read-write-plaintext-only","-webkit-user-select":"auto|none|text|all","accent-color":"auto|<color>","align-content":"normal|<baseline-position>|<content-distribution>|<overflow-position>? <content-position>","align-items":"normal|stretch|<baseline-position>|[<overflow-position>? <self-position>]|anchor-center","align-self":"auto|normal|stretch|<baseline-position>|<overflow-position>? <self-position>|anchor-center","align-tracks":"[normal|<baseline-position>|<content-distribution>|<overflow-position>? <content-position>]#","alignment-baseline":"auto|baseline|before-edge|text-before-edge|middle|central|after-edge|text-after-edge|ideographic|alphabetic|hanging|mathematical",all:"initial|inherit|unset|revert|revert-layer","anchor-name":"none|<dashed-ident>#","anchor-scope":"none|all|<dashed-ident>#",animation:"<single-animation>#","animation-composition":"<single-animation-composition>#","animation-delay":"<time>#","animation-direction":"<single-animation-direction>#","animation-duration":"[auto|<time [0s,\u221E]>]#","animation-fill-mode":"<single-animation-fill-mode>#","animation-iteration-count":"<single-animation-iteration-count>#","animation-name":"[none|<keyframes-name>]#","animation-play-state":"<single-animation-play-state>#","animation-range":"[<'animation-range-start'> <'animation-range-end'>?]#","animation-range-end":"[normal|<length-percentage>|<timeline-range-name> <length-percentage>?]#","animation-range-start":"[normal|<length-percentage>|<timeline-range-name> <length-percentage>?]#","animation-timeline":"<single-animation-timeline>#","animation-timing-function":"<easing-function>#","animation-trigger":"[none|[<dashed-ident> <animation-action>+]+]#",appearance:"none|auto|<compat-auto>|<compat-special>","aspect-ratio":"auto||<ratio>","backdrop-filter":"none|<filter-value-list>","backface-visibility":"visible|hidden",background:"<bg-layer>#? , <final-bg-layer>","background-attachment":"<attachment>#","background-blend-mode":"<blend-mode>#","background-clip":"<bg-clip>#","background-color":"<color>","background-image":"<bg-image>#","background-origin":"<visual-box>#","background-position":"<bg-position>#","background-position-x":"[center|[[left|right|x-start|x-end]? <length-percentage>?]!]#","background-position-y":"[center|[[top|bottom|y-start|y-end]? <length-percentage>?]!]#","background-repeat":"<repeat-style>#","background-size":"<bg-size>#","baseline-shift":"baseline|sub|super|<svg-length>","baseline-source":"auto|first|last","block-size":"<'width'>",border:"<line-width>||<line-style>||<color>","border-block":"<'border-block-start'>","border-block-color":"<'border-top-color'>{1,2}","border-block-end":"<'border-top-width'>||<'border-top-style'>||<color>","border-block-end-color":"<'border-top-color'>","border-block-end-style":"<'border-top-style'>","border-block-end-width":"<'border-top-width'>","border-block-start":"<'border-top-width'>||<'border-top-style'>||<color>","border-block-start-color":"<'border-top-color'>","border-block-start-style":"<'border-top-style'>","border-block-start-width":"<'border-top-width'>","border-block-style":"<'border-top-style'>{1,2}","border-block-width":"<'border-top-width'>{1,2}","border-bottom":"<line-width>||<line-style>||<color>","border-bottom-color":"<'border-top-color'>","border-bottom-left-radius":"<length-percentage [0,\u221E]>{1,2}","border-bottom-right-radius":"<length-percentage [0,\u221E]>{1,2}","border-bottom-style":"<line-style>","border-bottom-width":"<line-width>","border-collapse":"separate|collapse","border-color":"<color>{1,4}","border-end-end-radius":"<'border-top-left-radius'>","border-end-start-radius":"<'border-top-left-radius'>","border-image":"<'border-image-source'>||<'border-image-slice'> [/ <'border-image-width'>|/ <'border-image-width'>? / <'border-image-outset'>]?||<'border-image-repeat'>","border-image-outset":"[<length [0,\u221E]>|<number [0,\u221E]>]{1,4}","border-image-repeat":"[stretch|repeat|round|space]{1,2}","border-image-slice":"[<number [0,\u221E]>|<percentage [0,\u221E]>]{1,4}&&fill?","border-image-source":"none|<image>","border-image-width":"[<length-percentage [0,\u221E]>|<number [0,\u221E]>|auto]{1,4}","border-inline":"<'border-block-start'>","border-inline-color":"<'border-top-color'>{1,2}","border-inline-end":"<'border-top-width'>||<'border-top-style'>||<color>","border-inline-end-color":"<'border-top-color'>","border-inline-end-style":"<'border-top-style'>","border-inline-end-width":"<'border-top-width'>","border-inline-start":"<'border-top-width'>||<'border-top-style'>||<color>","border-inline-start-color":"<'border-top-color'>","border-inline-start-style":"<'border-top-style'>","border-inline-start-width":"<'border-top-width'>","border-inline-style":"<'border-top-style'>{1,2}","border-inline-width":"<'border-top-width'>{1,2}","border-left":"<line-width>||<line-style>||<color>","border-left-color":"<color>","border-left-style":"<line-style>","border-left-width":"<line-width>","border-radius":"<length-percentage [0,\u221E]>{1,4} [/ <length-percentage [0,\u221E]>{1,4}]?","border-right":"<line-width>||<line-style>||<color>","border-right-color":"<color>","border-right-style":"<line-style>","border-right-width":"<line-width>","border-spacing":"<length>{1,2}","border-start-end-radius":"<'border-top-left-radius'>","border-start-start-radius":"<'border-top-left-radius'>","border-style":"<line-style>{1,4}","border-top":"<line-width>||<line-style>||<color>","border-top-color":"<color>","border-top-left-radius":"<length-percentage [0,\u221E]>{1,2}","border-top-right-radius":"<length-percentage [0,\u221E]>{1,2}","border-top-style":"<line-style>","border-top-width":"<line-width>","border-width":"<line-width>{1,4}",bottom:"auto|<length-percentage>|<anchor()>|<anchor-size()>","box-align":"start|center|end|baseline|stretch","box-decoration-break":"slice|clone","box-direction":"normal|reverse|inherit","box-flex":"<number>","box-flex-group":"<integer>","box-lines":"single|multiple","box-ordinal-group":"<integer>","box-orient":"horizontal|vertical|inline-axis|block-axis|inherit","box-pack":"start|center|end|justify","box-shadow":"none|<shadow>#","box-sizing":"content-box|border-box","break-after":"auto|avoid|always|all|avoid-page|page|left|right|recto|verso|avoid-column|column|avoid-region|region","break-before":"auto|avoid|always|all|avoid-page|page|left|right|recto|verso|avoid-column|column|avoid-region|region","break-inside":"auto|avoid|avoid-page|avoid-column|avoid-region","caption-side":"top|bottom",caret:"<'caret-color'>||<'caret-animation'>||<'caret-shape'>","caret-animation":"auto|manual","caret-color":"auto|<color>","caret-shape":"auto|bar|block|underscore",clear:"none|left|right|both|inline-start|inline-end",clip:"<shape>|auto","clip-path":"<clip-source>|[<basic-shape>||<geometry-box>]|none","clip-rule":"nonzero|evenodd",color:"<color>","color-interpolation-filters":"auto|sRGB|linearRGB","color-scheme":"normal|[light|dark|<custom-ident>]+&&only?","column-count":"<integer>|auto","column-fill":"auto|balance","column-gap":"normal|<length-percentage>","column-height":"auto|<length [0,\u221E]>","column-rule":"<'column-rule-width'>||<'column-rule-style'>||<'column-rule-color'>","column-rule-color":"<color>","column-rule-style":"<'border-style'>","column-rule-width":"<'border-width'>","column-span":"none|all","column-width":"auto|<length [0,\u221E]>","column-wrap":"auto|nowrap|wrap",columns:"[<'column-width'>||<'column-count'>] [/ <'column-height'>]?",contain:"none|strict|content|[[size||inline-size]||layout||style||paint]","contain-intrinsic-block-size":"auto? [none|<length>]","contain-intrinsic-height":"auto? [none|<length>]","contain-intrinsic-inline-size":"auto? [none|<length>]","contain-intrinsic-size":"[auto? [none|<length>]]{1,2}","contain-intrinsic-width":"auto? [none|<length>]",container:"<'container-name'> [/ <'container-type'>]?","container-name":"none|<custom-ident>+","container-type":"normal||[size|inline-size]",content:"normal|none|[<content-replacement>|<content-list>] [/ [<string>|<counter>|<attr()>]+]?","content-visibility":"visible|auto|hidden","corner-block-end-shape":"<corner-shape-value>{1,2}","corner-block-start-shape":"<corner-shape-value>{1,2}","corner-bottom-shape":"<corner-shape-value>{1,2}","corner-bottom-left-shape":"<corner-shape-value>","corner-bottom-right-shape":"<corner-shape-value>","corner-end-end-shape":"<corner-shape-value>","corner-end-start-shape":"<corner-shape-value>","corner-inline-end-shape":"<corner-shape-value>{1,2}","corner-inline-start-shape":"<corner-shape-value>{1,2}","corner-left-shape":"<corner-shape-value>{1,2}","corner-right-shape":"<corner-shape-value>{1,2}","corner-shape":"<corner-shape-value>{1,4}","corner-start-start-shape":"<corner-shape-value>","corner-start-end-shape":"<corner-shape-value>","corner-top-shape":"<corner-shape-value>{1,2}","corner-top-left-shape":"<corner-shape-value>","corner-top-right-shape":"<corner-shape-value>","counter-increment":"[<counter-name> <integer>?]+|none","counter-reset":"[<counter-name> <integer>?|<reversed-counter-name> <integer>?]+|none","counter-set":"[<counter-name> <integer>?]+|none",cursor:"[[<url> [<x> <y>]? ,]* [auto|default|none|context-menu|help|pointer|progress|wait|cell|crosshair|text|vertical-text|alias|copy|move|no-drop|not-allowed|e-resize|n-resize|ne-resize|nw-resize|s-resize|se-resize|sw-resize|w-resize|ew-resize|ns-resize|nesw-resize|nwse-resize|col-resize|row-resize|all-scroll|zoom-in|zoom-out|grab|grabbing|hand|-webkit-grab|-webkit-grabbing|-webkit-zoom-in|-webkit-zoom-out|-moz-grab|-moz-grabbing|-moz-zoom-in|-moz-zoom-out]]",cx:"<length>|<percentage>",cy:"<length>|<percentage>",d:"none|path( <string> )",direction:"ltr|rtl",display:"[<display-outside>||<display-inside>]|<display-listitem>|<display-internal>|<display-box>|<display-legacy>|<-non-standard-display>","dominant-baseline":"auto|use-script|no-change|reset-size|ideographic|alphabetic|hanging|mathematical|central|middle|text-after-edge|text-before-edge","dynamic-range-limit":"standard|no-limit|constrained|<dynamic-range-limit-mix()>","empty-cells":"show|hide","field-sizing":"content|fixed",fill:"<paint>","fill-opacity":"<number-zero-one>|<percentage>","fill-rule":"nonzero|evenodd",filter:"none|<filter-value-list>|<-ms-filter-function-list>",flex:"none|[<'flex-grow'> <'flex-shrink'>?||<'flex-basis'>]","flex-basis":"content|<'width'>","flex-direction":"row|row-reverse|column|column-reverse","flex-flow":"<'flex-direction'>||<'flex-wrap'>","flex-grow":"<number>","flex-shrink":"<number>","flex-wrap":"nowrap|wrap|wrap-reverse",float:"left|right|none|inline-start|inline-end","flood-color":"<color>","flood-opacity":"<'opacity'>",font:"[[<'font-style'>||<font-variant-css2>||<'font-weight'>||<font-width-css3>]? <'font-size'> [/ <'line-height'>]? <'font-family'>#]|<system-family-name>|<-non-standard-font>","font-family":"[<family-name>|<generic-family>]#","font-feature-settings":"normal|<feature-tag-value>#","font-kerning":"auto|normal|none","font-language-override":"normal|<string>","font-optical-sizing":"auto|none","font-palette":"normal|light|dark|<palette-identifier>|<palette-mix()>","font-size":"<absolute-size>|<relative-size>|<length-percentage [0,\u221E]>|math","font-size-adjust":"none|[ex-height|cap-height|ch-width|ic-width|ic-height]? [from-font|<number>]","font-smooth":"auto|never|always|<absolute-size>|<length>","font-stretch":"<font-stretch-absolute>","font-style":"normal|italic|oblique <angle>?","font-synthesis":"none|[weight||style||small-caps||position]","font-synthesis-position":"auto|none","font-synthesis-small-caps":"auto|none","font-synthesis-style":"auto|none","font-synthesis-weight":"auto|none","font-variant":"normal|none|[<common-lig-values>||<discretionary-lig-values>||<historical-lig-values>||<contextual-alt-values>||stylistic( <feature-value-name> )||historical-forms||styleset( <feature-value-name># )||character-variant( <feature-value-name># )||swash( <feature-value-name> )||ornaments( <feature-value-name> )||annotation( <feature-value-name> )||[small-caps|all-small-caps|petite-caps|all-petite-caps|unicase|titling-caps]||<numeric-figure-values>||<numeric-spacing-values>||<numeric-fraction-values>||ordinal||slashed-zero||<east-asian-variant-values>||<east-asian-width-values>||ruby]","font-variant-alternates":"normal|[stylistic( <feature-value-name> )||historical-forms||styleset( <feature-value-name># )||character-variant( <feature-value-name># )||swash( <feature-value-name> )||ornaments( <feature-value-name> )||annotation( <feature-value-name> )]","font-variant-caps":"normal|small-caps|all-small-caps|petite-caps|all-petite-caps|unicase|titling-caps","font-variant-east-asian":"normal|[<east-asian-variant-values>||<east-asian-width-values>||ruby]","font-variant-emoji":"normal|text|emoji|unicode","font-variant-ligatures":"normal|none|[<common-lig-values>||<discretionary-lig-values>||<historical-lig-values>||<contextual-alt-values>]","font-variant-numeric":"normal|[<numeric-figure-values>||<numeric-spacing-values>||<numeric-fraction-values>||ordinal||slashed-zero]","font-variant-position":"normal|sub|super","font-variation-settings":"normal|[<string> <number>]#","font-weight":"<font-weight-absolute>|bolder|lighter","font-width":"normal|<percentage [0,\u221E]>|ultra-condensed|extra-condensed|condensed|semi-condensed|semi-expanded|expanded|extra-expanded|ultra-expanded","forced-color-adjust":"auto|none|preserve-parent-color",gap:"<'row-gap'> <'column-gap'>?",grid:"<'grid-template'>|<'grid-template-rows'> / [auto-flow&&dense?] <'grid-auto-columns'>?|[auto-flow&&dense?] <'grid-auto-rows'>? / <'grid-template-columns'>","grid-area":"<grid-line> [/ <grid-line>]{0,3}","grid-auto-columns":"<track-size>+","grid-auto-flow":"[row|column]||dense","grid-auto-rows":"<track-size>+","grid-column":"<grid-line> [/ <grid-line>]?","grid-column-end":"<grid-line>","grid-column-gap":"<length-percentage>","grid-column-start":"<grid-line>","grid-gap":"<'grid-row-gap'> <'grid-column-gap'>?","grid-row":"<grid-line> [/ <grid-line>]?","grid-row-end":"<grid-line>","grid-row-gap":"<length-percentage>","grid-row-start":"<grid-line>","grid-template":"none|[<'grid-template-rows'> / <'grid-template-columns'>]|[<line-names>? <string> <track-size>? <line-names>?]+ [/ <explicit-track-list>]?","grid-template-areas":"none|<string>+","grid-template-columns":"none|<track-list>|<auto-track-list>|subgrid <line-name-list>?","grid-template-rows":"none|<track-list>|<auto-track-list>|subgrid <line-name-list>?","hanging-punctuation":"none|[first||[force-end|allow-end]||last]",height:"auto|<length-percentage [0,\u221E]>|min-content|max-content|fit-content|fit-content( <length-percentage [0,\u221E]> )|<calc-size()>|<anchor-size()>|stretch|<-non-standard-size>","hyphenate-character":"auto|<string>","hyphenate-limit-chars":"[auto|<integer>]{1,3}",hyphens:"none|manual|auto","image-orientation":"from-image|<angle>|[<angle>? flip]","image-rendering":"auto|crisp-edges|pixelated|smooth|optimizeSpeed|optimizeQuality|<-non-standard-image-rendering>","image-resolution":"[from-image||<resolution>]&&snap?","ime-mode":"auto|normal|active|inactive|disabled","initial-letter":"normal|[<number> <integer>?]","initial-letter-align":"[auto|alphabetic|hanging|ideographic]","inline-size":"<'width'>",inset:"<'top'>{1,4}","inset-block":"<'top'>{1,2}","inset-block-end":"<'top'>","inset-block-start":"<'top'>","inset-inline":"<'top'>{1,2}","inset-inline-end":"<'top'>","inset-inline-start":"<'top'>","interpolate-size":"numeric-only|allow-keywords",isolation:"auto|isolate",interactivity:"auto|inert","interest-delay":"<'interest-delay-start'>{1,2}","interest-delay-end":"normal|<time>","interest-delay-start":"normal|<time>","justify-content":"normal|<content-distribution>|<overflow-position>? [<content-position>|left|right]","justify-items":"normal|stretch|<baseline-position>|<overflow-position>? [<self-position>|left|right]|legacy|legacy&&[left|right|center]|anchor-center","justify-self":"auto|normal|stretch|<baseline-position>|<overflow-position>? [<self-position>|left|right]|anchor-center","justify-tracks":"[normal|<content-distribution>|<overflow-position>? [<content-position>|left|right]]#",left:"auto|<length-percentage>|<anchor()>|<anchor-size()>","letter-spacing":"normal|<length-percentage>","lighting-color":"<color>","line-break":"auto|loose|normal|strict|anywhere","line-clamp":"none|<integer>","line-height":"normal|<number>|<length>|<percentage>","line-height-step":"<length>","list-style":"<'list-style-type'>||<'list-style-position'>||<'list-style-image'>","list-style-image":"<image>|none","list-style-position":"inside|outside","list-style-type":"<counter-style>|<string>|none",margin:"<'margin-top'>{1,4}","margin-block":"<'margin-top'>{1,2}","margin-block-end":"<'margin-top'>","margin-block-start":"<'margin-top'>","margin-bottom":"<length-percentage>|auto|<anchor-size()>","margin-inline":"<'margin-top'>{1,2}","margin-inline-end":"<'margin-top'>","margin-inline-start":"<'margin-top'>","margin-left":"<length-percentage>|auto|<anchor-size()>","margin-right":"<length-percentage>|auto|<anchor-size()>","margin-top":"<length-percentage>|auto|<anchor-size()>","margin-trim":"none|in-flow|all",marker:"none|<url>","marker-end":"none|<url>","marker-mid":"none|<url>","marker-start":"none|<url>",mask:"<mask-layer>#","mask-border":"<'mask-border-source'>||<'mask-border-slice'> [/ <'mask-border-width'>? [/ <'mask-border-outset'>]?]?||<'mask-border-repeat'>||<'mask-border-mode'>","mask-border-mode":"luminance|alpha","mask-border-outset":"[<length>|<number>]{1,4}","mask-border-repeat":"[stretch|repeat|round|space]{1,2}","mask-border-slice":"<number-percentage>{1,4} fill?","mask-border-source":"none|<image>","mask-border-width":"[<length-percentage>|<number>|auto]{1,4}","mask-clip":"[<coord-box>|no-clip]#","mask-composite":"<compositing-operator>#","mask-image":"<mask-reference>#","mask-mode":"<masking-mode>#","mask-origin":"<coord-box>#","mask-position":"<position>#","mask-repeat":"<repeat-style>#","mask-size":"<bg-size>#","mask-type":"luminance|alpha","masonry-auto-flow":"[pack|next]||[definite-first|ordered]","math-depth":"auto-add|add( <integer> )|<integer>","math-shift":"normal|compact","math-style":"normal|compact","max-block-size":"<'max-width'>","max-height":"none|<length-percentage [0,\u221E]>|min-content|max-content|fit-content|fit-content( <length-percentage [0,\u221E]> )|<calc-size()>|<anchor-size()>|stretch|<-non-standard-size>","max-inline-size":"<'max-width'>","max-lines":"none|<integer>","max-width":"none|<length-percentage [0,\u221E]>|min-content|max-content|fit-content|fit-content( <length-percentage [0,\u221E]> )|<calc-size()>|<anchor-size()>|stretch|<-non-standard-size>","min-block-size":"<'min-width'>","min-height":"auto|<length-percentage [0,\u221E]>|min-content|max-content|fit-content|fit-content( <length-percentage [0,\u221E]> )|<calc-size()>|<anchor-size()>|stretch|<-non-standard-size>","min-inline-size":"<'min-width'>","min-width":"auto|<length-percentage [0,\u221E]>|min-content|max-content|fit-content|fit-content( <length-percentage [0,\u221E]> )|<calc-size()>|<anchor-size()>|stretch|<-non-standard-size>","mix-blend-mode":"<blend-mode>|plus-darker|plus-lighter","object-fit":"fill|contain|cover|none|scale-down","object-position":"<position>","object-view-box":"none|<basic-shape-rect>",offset:"[<'offset-position'>? [<'offset-path'> [<'offset-distance'>||<'offset-rotate'>]?]?]! [/ <'offset-anchor'>]?","offset-anchor":"auto|<position>","offset-distance":"<length-percentage>","offset-path":"none|<offset-path>||<coord-box>","offset-position":"normal|auto|<position>","offset-rotate":"[auto|reverse]||<angle>",opacity:"<opacity-value>",order:"<integer>",orphans:"<integer>",outline:"<'outline-width'>||<'outline-style'>||<'outline-color'>","outline-color":"auto|<color>","outline-offset":"<length>","outline-style":"auto|<outline-line-style>","outline-width":"<line-width>",overflow:"[visible|hidden|clip|scroll|auto]{1,2}|<-non-standard-overflow>","overflow-anchor":"auto|none","overflow-block":"visible|hidden|clip|scroll|auto|<-non-standard-overflow>","overflow-clip-box":"padding-box|content-box","overflow-clip-margin":"<visual-box>||<length [0,\u221E]>","overflow-inline":"visible|hidden|clip|scroll|auto|<-non-standard-overflow>","overflow-wrap":"normal|break-word|anywhere","overflow-x":"visible|hidden|clip|scroll|auto|<-non-standard-overflow>","overflow-y":"visible|hidden|clip|scroll|auto|<-non-standard-overflow>",overlay:"none|auto","overscroll-behavior":"[contain|none|auto]{1,2}","overscroll-behavior-block":"contain|none|auto","overscroll-behavior-inline":"contain|none|auto","overscroll-behavior-x":"contain|none|auto","overscroll-behavior-y":"contain|none|auto",padding:"<'padding-top'>{1,4}","padding-block":"<'padding-top'>{1,2}","padding-block-end":"<'padding-top'>","padding-block-start":"<'padding-top'>","padding-bottom":"<length-percentage [0,\u221E]>","padding-inline":"<'padding-top'>{1,2}","padding-inline-end":"<'padding-top'>","padding-inline-start":"<'padding-top'>","padding-left":"<length-percentage [0,\u221E]>","padding-right":"<length-percentage [0,\u221E]>","padding-top":"<length-percentage [0,\u221E]>",page:"auto|<custom-ident>","page-break-after":"auto|always|avoid|left|right|recto|verso","page-break-before":"auto|always|avoid|left|right|recto|verso","page-break-inside":"auto|avoid","paint-order":"normal|[fill||stroke||markers]",perspective:"none|<length>","perspective-origin":"<position>","place-content":"<'align-content'> <'justify-content'>?","place-items":"<'align-items'> <'justify-items'>?","place-self":"<'align-self'> <'justify-self'>?","pointer-events":"auto|none|visiblePainted|visibleFill|visibleStroke|visible|painted|fill|stroke|all|inherit",position:"static|relative|absolute|sticky|fixed|-webkit-sticky","position-anchor":"auto|none|<anchor-name>","position-area":"none|<position-area>","position-try":"<'position-try-order'>? <'position-try-fallbacks'>","position-try-fallbacks":"none|[[<dashed-ident>||<try-tactic>]|<'position-area'>]#","position-try-order":"normal|<try-size>","position-visibility":"always|[anchors-valid||anchors-visible||no-overflow]","print-color-adjust":"economy|exact",quotes:"none|auto|[<string> <string>]+",r:"<length>|<percentage>","reading-flow":"normal|source-order|flex-visual|flex-flow|grid-rows|grid-columns|grid-order","reading-order":"<integer>",resize:"none|both|horizontal|vertical|block|inline",right:"auto|<length-percentage>|<anchor()>|<anchor-size()>",rotate:"none|<angle>|[x|y|z|<number>{3}]&&<angle>","row-gap":"normal|<length-percentage>","ruby-align":"start|center|space-between|space-around","ruby-merge":"separate|collapse|auto","ruby-overhang":"auto|none","ruby-position":"[alternate||[over|under]]|inter-character",rx:"<length>|<percentage>",ry:"<length>|<percentage>",scale:"none|[<number>|<percentage>]{1,3}","scroll-behavior":"auto|smooth","scroll-initial-target":"none|nearest","scroll-margin":"<length>{1,4}","scroll-margin-block":"<length>{1,2}","scroll-margin-block-end":"<length>","scroll-margin-block-start":"<length>","scroll-margin-bottom":"<length>","scroll-margin-inline":"<length>{1,2}","scroll-margin-inline-end":"<length>","scroll-margin-inline-start":"<length>","scroll-margin-left":"<length>","scroll-margin-right":"<length>","scroll-margin-top":"<length>","scroll-marker-group":"none|before|after","scroll-padding":"[auto|<length-percentage>]{1,4}","scroll-padding-block":"[auto|<length-percentage>]{1,2}","scroll-padding-block-end":"auto|<length-percentage>","scroll-padding-block-start":"auto|<length-percentage>","scroll-padding-bottom":"auto|<length-percentage>","scroll-padding-inline":"[auto|<length-percentage>]{1,2}","scroll-padding-inline-end":"auto|<length-percentage>","scroll-padding-inline-start":"auto|<length-percentage>","scroll-padding-left":"auto|<length-percentage>","scroll-padding-right":"auto|<length-percentage>","scroll-padding-top":"auto|<length-percentage>","scroll-snap-align":"[none|start|end|center]{1,2}","scroll-snap-coordinate":"none|<position>#","scroll-snap-destination":"<position>","scroll-snap-points-x":"none|repeat( <length-percentage> )","scroll-snap-points-y":"none|repeat( <length-percentage> )","scroll-snap-stop":"normal|always","scroll-snap-type":"none|[x|y|block|inline|both] [mandatory|proximity]?","scroll-snap-type-x":"none|mandatory|proximity","scroll-snap-type-y":"none|mandatory|proximity","scroll-target-group":"none|auto","scroll-timeline":"[<'scroll-timeline-name'> <'scroll-timeline-axis'>?]#","scroll-timeline-axis":"[block|inline|x|y]#","scroll-timeline-name":"[none|<dashed-ident>]#","scrollbar-color":"auto|<color>{2}","scrollbar-gutter":"auto|stable&&both-edges?","scrollbar-width":"auto|thin|none","shape-image-threshold":"<opacity-value>","shape-margin":"<length-percentage>","shape-outside":"none|[<shape-box>||<basic-shape>]|<image>","shape-rendering":"auto|optimizeSpeed|crispEdges|geometricPrecision","speak-as":"normal|spell-out||digits||[literal-punctuation|no-punctuation]","stop-color":"<'color'>","stop-opacity":"<'opacity'>",stroke:"<paint>","stroke-color":"<color>","stroke-dasharray":"none|[<svg-length>+]#","stroke-dashoffset":"<svg-length>","stroke-linecap":"butt|round|square","stroke-linejoin":"miter|round|bevel","stroke-miterlimit":"<number-one-or-greater>","stroke-opacity":"<'opacity'>","stroke-width":"<svg-length>","tab-size":"<integer>|<length>","table-layout":"auto|fixed","text-align":"start|end|left|right|center|justify|match-parent","text-align-last":"auto|start|end|left|right|center|justify","text-anchor":"start|middle|end","text-autospace":"normal|<autospace>|auto","text-box":"normal|<'text-box-trim'>||<'text-box-edge'>","text-box-edge":"auto|<text-edge>","text-box-trim":"none|trim-start|trim-end|trim-both","text-combine-upright":"none|all|[digits <integer>?]","text-decoration":"<'text-decoration-line'>||<'text-decoration-style'>||<'text-decoration-color'>||<'text-decoration-thickness'>","text-decoration-color":"<color>","text-decoration-inset":"<length>{1,2}|auto","text-decoration-line":"none|[underline||overline||line-through||blink]|spelling-error|grammar-error","text-decoration-skip":"none|[objects||[spaces|[leading-spaces||trailing-spaces]]||edges||box-decoration]","text-decoration-skip-ink":"auto|all|none","text-decoration-style":"solid|double|dotted|dashed|wavy","text-decoration-thickness":"auto|from-font|<length>|<percentage>","text-emphasis":"<'text-emphasis-style'>||<'text-emphasis-color'>","text-emphasis-color":"<color>","text-emphasis-position":"auto|[over|under]&&[right|left]?","text-emphasis-style":"none|[[filled|open]||[dot|circle|double-circle|triangle|sesame]]|<string>","text-indent":"<length-percentage>&&hanging?&&each-line?","text-justify":"auto|inter-character|inter-word|none","text-orientation":"mixed|upright|sideways","text-overflow":"[clip|ellipsis|<string>]{1,2}","text-rendering":"auto|optimizeSpeed|optimizeLegibility|geometricPrecision","text-shadow":"none|<shadow-t>#","text-size-adjust":"none|auto|<percentage>","text-spacing-trim":"space-all|normal|space-first|trim-start","text-transform":"none|[capitalize|uppercase|lowercase]||full-width||full-size-kana|math-auto","text-underline-offset":"auto|<length>|<percentage>","text-underline-position":"auto|from-font|[under||[left|right]]","text-wrap":"<'text-wrap-mode'>||<'text-wrap-style'>","text-wrap-mode":"wrap|nowrap","text-wrap-style":"auto|balance|stable|pretty","timeline-scope":"none|<dashed-ident>#","timeline-trigger":"none|[<'timeline-trigger-name'> <'timeline-trigger-source'> <'timeline-trigger-range'> ['/' <'timeline-trigger-exit-range'>]?]#","timeline-trigger-name":"none|<dashed-ident>#","timeline-trigger-exit-range":"[<'timeline-trigger-exit-range-start'> <'timeline-trigger-exit-range-end'>?]#","timeline-trigger-exit-range-end":"[auto|normal|<length-percentage>|<timeline-range-name> <length-percentage>?]#","timeline-trigger-exit-range-start":"[auto|normal|<length-percentage>|<timeline-range-name> <length-percentage>?]#","timeline-trigger-range":"[<'timeline-trigger-range-start'> <'timeline-trigger-range-end'>?]#","timeline-trigger-range-end":"[normal|<length-percentage>|<timeline-range-name> <length-percentage>?]#","timeline-trigger-range-start":"[normal|<length-percentage>|<timeline-range-name> <length-percentage>?]#","timeline-trigger-source":"<single-animation-timeline>#",top:"auto|<length-percentage>|<anchor()>|<anchor-size()>","touch-action":"auto|none|[[pan-x|pan-left|pan-right]||[pan-y|pan-up|pan-down]||pinch-zoom]|manipulation",transform:"none|<transform-list>","transform-box":"content-box|border-box|fill-box|stroke-box|view-box","transform-origin":"[<length-percentage>|left|center|right|top|bottom]|[[<length-percentage>|left|center|right]&&[<length-percentage>|top|center|bottom]] <length>?","transform-style":"flat|preserve-3d",transition:"<single-transition>#","transition-behavior":"<transition-behavior-value>#","transition-delay":"<time>#","transition-duration":"<time>#","transition-property":"none|<single-transition-property>#","transition-timing-function":"<easing-function>#",translate:"none|<length-percentage> [<length-percentage> <length>?]?","trigger-scope":"none|all|<dashed-ident>#","unicode-bidi":"normal|embed|isolate|bidi-override|isolate-override|plaintext|-moz-isolate|-moz-isolate-override|-moz-plaintext|-webkit-isolate|-webkit-isolate-override|-webkit-plaintext","user-select":"auto|text|none|all","vector-effect":"none|non-scaling-stroke|non-scaling-size|non-rotation|fixed-position","vertical-align":"baseline|sub|super|text-top|text-bottom|middle|top|bottom|<percentage>|<length>","view-timeline":"[<'view-timeline-name'> [<'view-timeline-axis'>||<'view-timeline-inset'>]?]#","view-timeline-axis":"[block|inline|x|y]#","view-timeline-inset":"[[auto|<length-percentage>]{1,2}]#","view-timeline-name":"[none|<dashed-ident>]#","view-transition-class":"none|<custom-ident>+","view-transition-name":"none|<custom-ident>|match-element",visibility:"visible|hidden|collapse","white-space":"normal|pre|pre-wrap|pre-line|<'white-space-collapse'>||<'text-wrap-mode'>","white-space-collapse":"collapse|preserve|preserve-breaks|preserve-spaces|break-spaces",widows:"<integer>",width:"auto|<length-percentage [0,\u221E]>|min-content|max-content|fit-content|fit-content( <length-percentage [0,\u221E]> )|<calc-size()>|<anchor-size()>|stretch|<-non-standard-size>","will-change":"auto|<animateable-feature>#","word-break":"normal|break-all|keep-all|break-word|auto-phrase","word-spacing":"normal|<length>","word-wrap":"normal|break-word","writing-mode":"horizontal-tb|vertical-rl|vertical-lr|sideways-rl|sideways-lr|<svg-writing-mode>",x:"<length>|<percentage>",y:"<length>|<percentage>","z-index":"auto|<integer>",zoom:"normal|reset|<number [0,\u221E]>||<percentage [0,\u221E]>","-moz-background-clip":"padding|border","-moz-border-radius-bottomleft":"<'border-bottom-left-radius'>","-moz-border-radius-bottomright":"<'border-bottom-right-radius'>","-moz-border-radius-topleft":"<'border-top-left-radius'>","-moz-border-radius-topright":"<'border-bottom-right-radius'>","-moz-control-character-visibility":"visible|hidden","-moz-osx-font-smoothing":"auto|grayscale","-moz-user-select":"none|text|all|-moz-none","-ms-flex-align":"start|end|center|baseline|stretch","-ms-flex-item-align":"auto|start|end|center|baseline|stretch","-ms-flex-line-pack":"start|end|center|justify|distribute|stretch","-ms-flex-negative":"<'flex-shrink'>","-ms-flex-pack":"start|end|center|justify|distribute","-ms-flex-order":"<integer>","-ms-flex-positive":"<'flex-grow'>","-ms-flex-preferred-size":"<'flex-basis'>","-ms-interpolation-mode":"nearest-neighbor|bicubic","-ms-grid-column-align":"start|end|center|stretch","-ms-grid-row-align":"start|end|center|stretch","-ms-hyphenate-limit-last":"none|always|column|page|spread","-webkit-background-clip":"[<visual-box>|border|padding|content|text]#","-webkit-column-break-after":"always|auto|avoid","-webkit-column-break-before":"always|auto|avoid","-webkit-column-break-inside":"always|auto|avoid","-webkit-font-smoothing":"auto|none|antialiased|subpixel-antialiased","-webkit-mask-box-image":"[<url>|<gradient>|none] [<length-percentage>{4} <-webkit-mask-box-repeat>{2}]?","-webkit-print-color-adjust":"economy|exact","-webkit-text-security":"none|circle|disc|square","-webkit-user-drag":"none|element|auto",behavior:"<url>+",cue:"<'cue-before'> <'cue-after'>?","cue-after":"<url> <decibel>?|none","cue-before":"<url> <decibel>?|none","glyph-orientation-horizontal":"<angle>","glyph-orientation-vertical":"<angle>",kerning:"auto|<svg-length>",pause:"<'pause-before'> <'pause-after'>?","pause-after":"<time>|none|x-weak|weak|medium|strong|x-strong","pause-before":"<time>|none|x-weak|weak|medium|strong|x-strong","position-try-options":"<'position-try-fallbacks'>",rest:"<'rest-before'> <'rest-after'>?","rest-after":"<time>|none|x-weak|weak|medium|strong|x-strong","rest-before":"<time>|none|x-weak|weak|medium|strong|x-strong",speak:"auto|never|always","voice-balance":"<number>|left|center|right|leftwards|rightwards","voice-duration":"auto|<time>","voice-family":"[[<family-name>|<generic-voice>] ,]* [<family-name>|<generic-voice>]|preserve","voice-pitch":"<frequency>&&absolute|[[x-low|low|medium|high|x-high]||[<frequency>|<semitones>|<percentage>]]","voice-range":"<frequency>&&absolute|[[x-low|low|medium|high|x-high]||[<frequency>|<semitones>|<percentage>]]","voice-rate":"[normal|x-slow|slow|medium|fast|x-fast]||<percentage>","voice-stress":"normal|strong|moderate|none|reduced","voice-volume":"silent|[[x-soft|soft|medium|loud|x-loud]||<decibel>]","white-space-trim":"none|discard-before||discard-after||discard-inner"},atrules:{charset:{prelude:"<string>",descriptors:null},"counter-style":{prelude:"<counter-style-name>",descriptors:{"additive-symbols":"[<integer [0,\u221E]>&&<symbol>]#",fallback:"<counter-style-name>",negative:"<symbol> <symbol>?",pad:"<integer [0,\u221E]>&&<symbol>",prefix:"<symbol>",range:"[[<integer>|infinite]{2}]#|auto","speak-as":"auto|bullets|numbers|words|spell-out|<counter-style-name>",suffix:"<symbol>",symbols:"<symbol>+",system:"cyclic|numeric|alphabetic|symbolic|additive|[fixed <integer>?]|[extends <counter-style-name>]"}},container:{prelude:"[<container-name>]? <container-condition>",descriptors:null},document:{prelude:"[<url>|url-prefix( <string> )|domain( <string> )|media-document( <string> )|regexp( <string> )]#",descriptors:null},"font-face":{prelude:null,descriptors:{"ascent-override":"normal|<percentage>","descent-override":"normal|<percentage>","font-display":"auto|block|swap|fallback|optional","font-family":"<family-name>","font-feature-settings":"normal|<feature-tag-value>#","font-stretch":"<font-stretch-absolute>{1,2}","font-style":"normal|italic|oblique <angle>{0,2}","font-variation-settings":"normal|[<string> <number>]#","font-weight":"<font-weight-absolute>{1,2}","line-gap-override":"normal|<percentage>","size-adjust":"<percentage>",src:"[<url> [format( <string># )]?|local( <family-name> )]#","unicode-range":"<urange>#"}},"font-feature-values":{prelude:"<family-name>#",descriptors:null},"font-palette-values":{prelude:"<dashed-ident>",descriptors:{"base-palette":"light|dark|<integer [0,\u221E]>","font-family":"<family-name>#","override-colors":"[<integer [0,\u221E]> <color>]#"}},import:{prelude:"[<string>|<url>] [layer|layer( <layer-name> )]? [supports( [<supports-condition>|<declaration>] )]? <media-query-list>?",descriptors:null},keyframes:{prelude:"<keyframes-name>",descriptors:null},layer:{prelude:"[<layer-name>#|<layer-name>?]",descriptors:null},media:{prelude:"<media-query-list>",descriptors:null},namespace:{prelude:"<namespace-prefix>? [<string>|<url>]",descriptors:null},page:{prelude:"<page-selector-list>",descriptors:{bleed:"auto|<length>",marks:"none|[crop||cross]","page-orientation":"upright|rotate-left|rotate-right",size:"<length [0,\u221E]>{1,2}|auto|[<page-size>||[portrait|landscape]]"}},"position-try":{prelude:"<dashed-ident>",descriptors:{top:"<'top'>",left:"<'left'>",bottom:"<'bottom'>",right:"<'right'>","inset-block-start":"<'inset-block-start'>","inset-block-end":"<'inset-block-end'>","inset-inline-start":"<'inset-inline-start'>","inset-inline-end":"<'inset-inline-end'>","inset-block":"<'inset-block'>","inset-inline":"<'inset-inline'>",inset:"<'inset'>","margin-top":"<'margin-top'>","margin-left":"<'margin-left'>","margin-bottom":"<'margin-bottom'>","margin-right":"<'margin-right'>","margin-block-start":"<'margin-block-start'>","margin-block-end":"<'margin-block-end'>","margin-inline-start":"<'margin-inline-start'>","margin-inline-end":"<'margin-inline-end'>",margin:"<'margin'>","margin-block":"<'margin-block'>","margin-inline":"<'margin-inline'>",width:"<'width'>",height:"<'height'>","min-width":"<'min-width'>","min-height":"<'min-height'>","max-width":"<'max-width'>","max-height":"<'max-height'>","block-size":"<'block-size'>","inline-size":"<'inline-size'>","min-block-size":"<'min-block-size'>","min-inline-size":"<'min-inline-size'>","max-block-size":"<'max-block-size'>","max-inline-size":"<'max-inline-size'>","align-self":"<'align-self'>|anchor-center","justify-self":"<'justify-self'>|anchor-center"}},property:{prelude:"<custom-property-name>",descriptors:{inherits:"true|false","initial-value":"<declaration-value>?",syntax:"<string>"}},scope:{prelude:"[( <scope-start> )]? [to ( <scope-end> )]?",descriptors:null},"starting-style":{prelude:null,descriptors:null},supports:{prelude:"<supports-condition>",descriptors:null},"view-transition":{prelude:null,descriptors:{navigation:"auto|none",types:"none|<custom-ident>+"}},"font-features-values":{prelude:"[<string>|<custom-ident>]+",descriptors:{"font-display":"auto|block|swap|fallback|optional"}}}};var Oo={};_(Oo,{AnPlusB:()=>gs,Atrule:()=>ys,AtrulePrelude:()=>bs,AttributeSelector:()=>ws,Block:()=>ks,Brackets:()=>Rs,CDC:()=>Es,CDO:()=>Fs,ClassSelector:()=>Ls,Combinator:()=>As,Comment:()=>Ns,Condition:()=>Us,Declaration:()=>Hs,DeclarationList:()=>js,Dimension:()=>Vs,Feature:()=>Ys,FeatureFunction:()=>qs,FeatureRange:()=>Zs,Function:()=>el,GeneralEnclosed:()=>il,Hash:()=>nl,IdSelector:()=>ll,Identifier:()=>al,Layer:()=>hl,LayerList:()=>ul,MediaQuery:()=>pl,MediaQueryList:()=>fl,NestingSelector:()=>Sl,Nth:()=>_l,Number:()=>wl,Operator:()=>kl,Parentheses:()=>Rl,Percentage:()=>El,PseudoClassSelector:()=>Fl,PseudoElementSelector:()=>Ll,Ratio:()=>Al,Raw:()=>Nl,Rule:()=>Ul,Scope:()=>Hl,Selector:()=>Bl,SelectorList:()=>Gl,String:()=>Xl,StyleSheet:()=>$l,SupportsDeclaration:()=>Zl,TypeSelector:()=>tc,UnicodeRange:()=>nc,Url:()=>cc,Value:()=>dc,WhiteSpace:()=>mc});var gs={};_(gs,{generate:()=>nS,name:()=>iS,parse:()=>ps,structure:()=>oS});var at=43,We=45,ur=110,si=!0,tS=!1;function mr(i,e){let t=this.tokenStart+i,o=this.charCodeAt(t);for((o===at||o===We)&&(e&&this.error("Number sign is not allowed"),t++);t<this.tokenEnd;t++)te(this.charCodeAt(t))||this.error("Integer is expected",t)}function Yi(i){return mr.call(this,0,i)}function Mt(i,e){if(!this.cmpChar(this.tokenStart+i,e)){let t="";switch(e){case ur:t="N is expected";break;case We:t="HyphenMinus is expected";break}this.error(t,this.tokenStart+i)}}function ms(){let i=0,e=0,t=this.tokenType;for(;t===13||t===25;)t=this.lookupType(++i);if(t!==10)if(this.isDelim(at,i)||this.isDelim(We,i)){e=this.isDelim(at,i)?at:We;do t=this.lookupType(++i);while(t===13||t===25);t!==10&&(this.skip(i),Yi.call(this,si))}else return null;return i>0&&this.skip(i),e===0&&(t=this.charCodeAt(this.tokenStart),t!==at&&t!==We&&this.error("Number sign is expected")),Yi.call(this,e!==0),e===We?"-"+this.consume(10):this.consume(10)}var iS="AnPlusB",oS={a:[String,null],b:[String,null]};function ps(){let i=this.tokenStart,e=null,t=null;if(this.tokenType===10)Yi.call(this,tS),t=this.consume(10);else if(this.tokenType===1&&this.cmpChar(this.tokenStart,We))switch(e="-1",Mt.call(this,1,ur),this.tokenEnd-this.tokenStart){case 2:this.next(),t=ms.call(this);break;case 3:Mt.call(this,2,We),this.next(),this.skipSC(),Yi.call(this,si),t="-"+this.consume(10);break;default:Mt.call(this,2,We),mr.call(this,3,si),this.next(),t=this.substrToCursor(i+2)}else if(this.tokenType===1||this.isDelim(at)&&this.lookupType(1)===1){let o=0;switch(e="1",this.isDelim(at)&&(o=1,this.next()),Mt.call(this,0,ur),this.tokenEnd-this.tokenStart){case 1:this.next(),t=ms.call(this);break;case 2:Mt.call(this,1,We),this.next(),this.skipSC(),Yi.call(this,si),t="-"+this.consume(10);break;default:Mt.call(this,1,We),mr.call(this,2,si),this.next(),t=this.substrToCursor(i+o+1)}}else if(this.tokenType===12){let o=this.charCodeAt(this.tokenStart),n=o===at||o===We,r=this.tokenStart+n;for(;r<this.tokenEnd&&te(this.charCodeAt(r));r++);r===this.tokenStart+n&&this.error("Integer is expected",this.tokenStart+n),Mt.call(this,r-this.tokenStart,ur),e=this.substring(i,r),r+1===this.tokenEnd?(this.next(),t=ms.call(this)):(Mt.call(this,r-this.tokenStart+1,We),r+2===this.tokenEnd?(this.next(),this.skipSC(),Yi.call(this,si),t="-"+this.consume(10)):(mr.call(this,r-this.tokenStart+2,si),this.next(),t=this.substrToCursor(r+1)))}else this.error();return e!==null&&e.charCodeAt(0)===at&&(e=e.substr(1)),t!==null&&t.charCodeAt(0)===at&&(t=t.substr(1)),{type:"AnPlusB",loc:this.getLocation(i,this.tokenStart),a:e,b:t}}function nS(i){if(i.a){let e=i.a==="+1"&&"n"||i.a==="1"&&"n"||i.a==="-1"&&"-n"||i.a+"n";if(i.b){let t=i.b[0]==="-"||i.b[0]==="+"?i.b:"+"+i.b;this.tokenize(e+t)}else this.tokenize(e)}else this.tokenize(i.b)}var ys={};_(ys,{generate:()=>cS,name:()=>aS,parse:()=>fs,structure:()=>lS,walkContext:()=>sS});function hm(){return this.Raw(this.consumeUntilLeftCurlyBracketOrSemicolon,!0)}function rS(){for(let i=1,e;e=this.lookupType(i);i++){if(e===24)return!0;if(e===23||e===3)return!1}return!1}var aS="Atrule",sS="atrule",lS={name:String,prelude:["AtrulePrelude","Raw",null],block:["Block",null]};function fs(i=!1){let e=this.tokenStart,t,o,n=null,r=null;switch(this.eat(3),t=this.substrToCursor(e+1),o=t.toLowerCase(),this.skipSC(),this.eof===!1&&this.tokenType!==23&&this.tokenType!==17&&(this.parseAtrulePrelude?n=this.parseWithFallback(this.AtrulePrelude.bind(this,t,i),hm):n=hm.call(this,this.tokenIndex),this.skipSC()),this.tokenType){case 17:this.next();break;case 23:hasOwnProperty.call(this.atrule,o)&&typeof this.atrule[o].block=="function"?r=this.atrule[o].block.call(this,i):r=this.Block(rS.call(this));break}return{type:"Atrule",loc:this.getLocation(e,this.tokenStart),name:t,prelude:n,block:r}}function cS(i){this.token(3,"@"+i.name),i.prelude!==null&&this.node(i.prelude),i.block?this.node(i.block):this.token(17,";")}var bs={};_(bs,{generate:()=>mS,name:()=>hS,parse:()=>Ss,structure:()=>uS,walkContext:()=>dS});var hS="AtrulePrelude",dS="atrulePrelude",uS={children:[[]]};function Ss(i){let e=null;return i!==null&&(i=i.toLowerCase()),this.skipSC(),hasOwnProperty.call(this.atrule,i)&&typeof this.atrule[i].prelude=="function"?e=this.atrule[i].prelude.call(this):e=this.readSequence(this.scope.AtrulePrelude),this.skipSC(),this.eof!==!0&&this.tokenType!==23&&this.tokenType!==17&&this.error("Semicolon or block is expected"),{type:"AtrulePrelude",loc:this.getLocationFromList(e),children:e}}function mS(i){this.children(i)}var ws={};_(ws,{generate:()=>vS,name:()=>bS,parse:()=>vs,structure:()=>_S});var pS=36,dm=42,pr=61,gS=94,_s=124,fS=126;function yS(){this.eof&&this.error("Unexpected end of input");let i=this.tokenStart,e=!1;return this.isDelim(dm)?(e=!0,this.next()):this.isDelim(_s)||this.eat(1),this.isDelim(_s)?this.charCodeAt(this.tokenStart+1)!==pr?(this.next(),this.eat(1)):e&&this.error("Identifier is expected",this.tokenEnd):e&&this.error("Vertical line is expected"),{type:"Identifier",loc:this.getLocation(i,this.tokenStart),name:this.substrToCursor(i)}}function SS(){let i=this.tokenStart,e=this.charCodeAt(i);return e!==pr&&e!==fS&&e!==gS&&e!==pS&&e!==dm&&e!==_s&&this.error("Attribute selector (=, ~=, ^=, $=, *=, |=) is expected"),this.next(),e!==pr&&(this.isDelim(pr)||this.error("Equal sign is expected"),this.next()),this.substrToCursor(i)}var bS="AttributeSelector",_S={name:"Identifier",matcher:[String,null],value:["String","Identifier",null],flags:[String,null]};function vs(){let i=this.tokenStart,e,t=null,o=null,n=null;return this.eat(19),this.skipSC(),e=yS.call(this),this.skipSC(),this.tokenType!==20&&(this.tokenType!==1&&(t=SS.call(this),this.skipSC(),o=this.tokenType===5?this.String():this.Identifier(),this.skipSC()),this.tokenType===1&&(n=this.consume(1),this.skipSC())),this.eat(20),{type:"AttributeSelector",loc:this.getLocation(i,this.tokenStart),name:e,matcher:t,value:o,flags:n}}function vS(i){this.token(9,"["),this.node(i.name),i.matcher!==null&&(this.tokenize(i.matcher),this.node(i.value)),i.flags!==null&&this.token(1,i.flags),this.token(9,"]")}var ks={};_(ks,{generate:()=>PS,name:()=>kS,parse:()=>xs,structure:()=>RS,walkContext:()=>CS});var wS=38;function pm(){return this.Raw(null,!0)}function um(){return this.parseWithFallback(this.Rule,pm)}function mm(){return this.Raw(this.consumeUntilSemicolonIncluded,!0)}function xS(){if(this.tokenType===17)return mm.call(this,this.tokenIndex);let i=this.parseWithFallback(this.Declaration,mm);return this.tokenType===17&&this.next(),i}var kS="Block",CS="block",RS={children:[["Atrule","Rule","Declaration"]]};function xs(i){let e=i?xS:um,t=this.tokenStart,o=this.createList();this.eat(23);e:for(;!this.eof;)switch(this.tokenType){case 24:break e;case 13:case 25:this.next();break;case 3:o.push(this.parseWithFallback(this.Atrule.bind(this,i),pm));break;default:i&&this.isDelim(wS)?o.push(um.call(this)):o.push(e.call(this))}return this.eof||this.eat(24),{type:"Block",loc:this.getLocation(t,this.tokenStart),children:o}}function PS(i){this.token(23,"{"),this.children(i,e=>{e.type==="Declaration"&&this.token(17,";")}),this.token(24,"}")}var Rs={};_(Rs,{generate:()=>FS,name:()=>ES,parse:()=>Cs,structure:()=>TS});var ES="Brackets",TS={children:[[]]};function Cs(i,e){let t=this.tokenStart,o=null;return this.eat(19),o=i.call(this,e),this.eof||this.eat(20),{type:"Brackets",loc:this.getLocation(t,this.tokenStart),children:o}}function FS(i){this.token(9,"["),this.children(i),this.token(9,"]")}var Es={};_(Es,{generate:()=>OS,name:()=>zS,parse:()=>Ps,structure:()=>LS});var zS="CDC",LS=[];function Ps(){let i=this.tokenStart;return this.eat(15),{type:"CDC",loc:this.getLocation(i,this.tokenStart)}}function OS(){this.token(15,"-->")}var Fs={};_(Fs,{generate:()=>NS,name:()=>AS,parse:()=>Ts,structure:()=>MS});var AS="CDO",MS=[];function Ts(){let i=this.tokenStart;return this.eat(14),{type:"CDO",loc:this.getLocation(i,this.tokenStart)}}function NS(){this.token(14,"<!--")}var Ls={};_(Ls,{generate:()=>HS,name:()=>US,parse:()=>zs,structure:()=>DS});var IS=46,US="ClassSelector",DS={name:String};function zs(){return this.eatDelim(IS),{type:"ClassSelector",loc:this.getLocation(this.tokenStart-1,this.tokenEnd),name:this.consume(1)}}function HS(i){this.token(9,"."),this.token(1,i.name)}var As={};_(As,{generate:()=>KS,name:()=>GS,parse:()=>Os,structure:()=>VS});var WS=43,gm=47,BS=62,jS=126,GS="Combinator",VS={name:String};function Os(){let i=this.tokenStart,e;switch(this.tokenType){case 13:e=" ";break;case 9:switch(this.charCodeAt(this.tokenStart)){case BS:case WS:case jS:this.next();break;case gm:this.next(),this.eatIdent("deep"),this.eatDelim(gm);break;default:this.error("Combinator is expected")}e=this.substrToCursor(i);break}return{type:"Combinator",loc:this.getLocation(i,this.tokenStart),name:e}}function KS(i){this.tokenize(i.name)}var Ns={};_(Ns,{generate:()=>JS,name:()=>qS,parse:()=>Ms,structure:()=>$S});var YS=42,XS=47,qS="Comment",$S={value:String};function Ms(){let i=this.tokenStart,e=this.tokenEnd;return this.eat(25),e-i+2>=2&&this.charCodeAt(e-2)===YS&&this.charCodeAt(e-1)===XS&&(e-=2),{type:"Comment",loc:this.getLocation(i,this.tokenStart),value:this.substring(i+2,e)}}function JS(i){this.token(25,"/*"+i.value+"*/")}var Us={};_(Us,{generate:()=>ib,name:()=>QS,parse:()=>Is,structure:()=>eb});var ZS=new Set([16,22,0]),QS="Condition",eb={kind:String,children:[["Identifier","Feature","FeatureFunction","FeatureRange","SupportsDeclaration"]]};function fm(i){return this.lookupTypeNonSC(1)===1&&ZS.has(this.lookupTypeNonSC(2))?this.Feature(i):this.FeatureRange(i)}var tb={media:fm,container:fm,supports(){return this.SupportsDeclaration()}};function Is(i="media"){let e=this.createList();e:for(;!this.eof;)switch(this.tokenType){case 25:case 13:this.next();continue;case 1:e.push(this.Identifier());break;case 21:{let t=this.parseWithFallback(()=>tb[i].call(this,i),()=>null);t||(t=this.parseWithFallback(()=>{this.eat(21);let o=this.Condition(i);return this.eat(22),o},()=>this.GeneralEnclosed(i))),e.push(t);break}case 2:{let t=this.parseWithFallback(()=>this.FeatureFunction(i),()=>null);t||(t=this.GeneralEnclosed(i)),e.push(t);break}default:break e}return e.isEmpty&&this.error("Condition is expected"),{type:"Condition",loc:this.getLocationFromList(e),kind:i,children:e}}function ib(i){i.children.forEach(e=>{e.type==="Condition"?(this.token(21,"("),this.node(e),this.token(22,")")):this.node(e)})}var Hs={};_(Hs,{generate:()=>pb,name:()=>db,parse:()=>Ds,structure:()=>mb,walkContext:()=>ub});var Sm=33,ob=35,nb=36,rb=38,ab=42,sb=43,ym=47;function lb(){return this.Raw(this.consumeUntilExclamationMarkOrSemicolon,!0)}function cb(){return this.Raw(this.consumeUntilExclamationMarkOrSemicolon,!1)}function hb(){let i=this.tokenIndex,e=this.Value();return e.type!=="Raw"&&this.eof===!1&&this.tokenType!==17&&this.isDelim(Sm)===!1&&this.isBalanceEdge(i)===!1&&this.error(),e}var db="Declaration",ub="declaration",mb={important:[Boolean,String],property:String,value:["Value","Raw"]};function Ds(){let i=this.tokenStart,e=this.tokenIndex,t=gb.call(this),o=vo(t),n=o?this.parseCustomProperty:this.parseValue,r=o?cb:lb,a=!1,s;this.skipSC(),this.eat(16);let c=this.tokenIndex;if(o||this.skipSC(),n?s=this.parseWithFallback(hb,r):s=r.call(this,this.tokenIndex),o&&s.type==="Value"&&s.children.isEmpty){for(let l=c-this.tokenIndex;l<=0;l++)if(this.lookupType(l)===13){s.children.appendData({type:"WhiteSpace",loc:null,value:" "});break}}return this.isDelim(Sm)&&(a=fb.call(this),this.skipSC()),this.eof===!1&&this.tokenType!==17&&this.isBalanceEdge(e)===!1&&this.error(),{type:"Declaration",loc:this.getLocation(i,this.tokenStart),important:a,property:t,value:s}}function pb(i){this.token(1,i.property),this.token(16,":"),this.node(i.value),i.important&&(this.token(9,"!"),this.token(1,i.important===!0?"important":i.important))}function gb(){let i=this.tokenStart;if(this.tokenType===9)switch(this.charCodeAt(this.tokenStart)){case ab:case nb:case sb:case ob:case rb:this.next();break;case ym:this.next(),this.isDelim(ym)&&this.next();break}return this.tokenType===4?this.eat(4):this.eat(1),this.substrToCursor(i)}function fb(){this.eat(9),this.skipSC();let i=this.consume(1);return i==="important"?!0:i}var js={};_(js,{generate:()=>_b,name:()=>Sb,parse:()=>Bs,structure:()=>bb});var yb=38;function Ws(){return this.Raw(this.consumeUntilSemicolonIncluded,!0)}var Sb="DeclarationList",bb={children:[["Declaration","Atrule","Rule"]]};function Bs(){let i=this.createList();for(;!this.eof;)switch(this.tokenType){case 13:case 25:case 17:this.next();break;case 3:i.push(this.parseWithFallback(this.Atrule.bind(this,!0),Ws));break;default:this.isDelim(yb)?i.push(this.parseWithFallback(this.Rule,Ws)):i.push(this.parseWithFallback(this.Declaration,Ws))}return{type:"DeclarationList",loc:this.getLocationFromList(i),children:i}}function _b(i){this.children(i,e=>{e.type==="Declaration"&&this.token(17,";")})}var Vs={};_(Vs,{generate:()=>xb,name:()=>vb,parse:()=>Gs,structure:()=>wb});var vb="Dimension",wb={value:String,unit:String};function Gs(){let i=this.tokenStart,e=this.consumeNumber(12);return{type:"Dimension",loc:this.getLocation(i,this.tokenStart),value:e,unit:this.substring(i+e.length,this.tokenStart)}}function xb(i){this.token(12,i.value+i.unit)}var Ys={};_(Ys,{generate:()=>Pb,name:()=>Cb,parse:()=>Ks,structure:()=>Rb});var kb=47,Cb="Feature",Rb={kind:String,name:String,value:["Identifier","Number","Dimension","Ratio","Function",null]};function Ks(i){let e=this.tokenStart,t,o=null;if(this.eat(21),this.skipSC(),t=this.consume(1),this.skipSC(),this.tokenType!==22){switch(this.eat(16),this.skipSC(),this.tokenType){case 10:this.lookupNonWSType(1)===9?o=this.Ratio():o=this.Number();break;case 12:o=this.Dimension();break;case 1:o=this.Identifier();break;case 2:o=this.parseWithFallback(()=>{let n=this.Function(this.readSequence,this.scope.Value);return this.skipSC(),this.isDelim(kb)&&this.error(),n},()=>this.Ratio());break;default:this.error("Number, dimension, ratio or identifier is expected")}this.skipSC()}return this.eof||this.eat(22),{type:"Feature",loc:this.getLocation(e,this.tokenStart),kind:i,name:t,value:o}}function Pb(i){this.token(21,"("),this.token(1,i.name),i.value!==null&&(this.token(16,":"),this.node(i.value)),this.token(22,")")}var qs={};_(qs,{generate:()=>zb,name:()=>Eb,parse:()=>Xs,structure:()=>Tb});var Eb="FeatureFunction",Tb={kind:String,feature:String,value:["Declaration","Selector"]};function Fb(i,e){let o=(this.features[i]||{})[e];return typeof o!="function"&&this.error(`Unknown feature ${e}()`),o}function Xs(i="unknown"){let e=this.tokenStart,t=this.consumeFunctionName(),o=Fb.call(this,i,t.toLowerCase());this.skipSC();let n=this.parseWithFallback(()=>{let r=this.tokenIndex,a=o.call(this);return this.eof===!1&&this.isBalanceEdge(r)===!1&&this.error(),a},()=>this.Raw(null,!1));return this.eof||this.eat(22),{type:"FeatureFunction",loc:this.getLocation(e,this.tokenStart),kind:i,feature:t,value:n}}function zb(i){this.token(2,i.feature+"("),this.node(i.value),this.token(22,")")}var Zs={};_(Zs,{generate:()=>Nb,name:()=>Ab,parse:()=>Js,structure:()=>Mb});var bm=47,Lb=60,_m=61,Ob=62,Ab="FeatureRange",Mb={kind:String,left:["Identifier","Number","Dimension","Ratio","Function"],leftComparison:String,middle:["Identifier","Number","Dimension","Ratio","Function"],rightComparison:[String,null],right:["Identifier","Number","Dimension","Ratio","Function",null]};function $s(){switch(this.skipSC(),this.tokenType){case 10:return this.isDelim(bm,this.lookupOffsetNonSC(1))?this.Ratio():this.Number();case 12:return this.Dimension();case 1:return this.Identifier();case 2:return this.parseWithFallback(()=>{let i=this.Function(this.readSequence,this.scope.Value);return this.skipSC(),this.isDelim(bm)&&this.error(),i},()=>this.Ratio());default:this.error("Number, dimension, ratio or identifier is expected")}}function vm(i){if(this.skipSC(),this.isDelim(Lb)||this.isDelim(Ob)){let e=this.source[this.tokenStart];return this.next(),this.isDelim(_m)?(this.next(),e+"="):e}if(this.isDelim(_m))return"=";this.error(`Expected ${i?'":", ':""}"<", ">", "=" or ")"`)}function Js(i="unknown"){let e=this.tokenStart;this.skipSC(),this.eat(21);let t=$s.call(this),o=vm.call(this,t.type==="Identifier"),n=$s.call(this),r=null,a=null;return this.lookupNonWSType(0)!==22&&(r=vm.call(this),a=$s.call(this)),this.skipSC(),this.eat(22),{type:"FeatureRange",loc:this.getLocation(e,this.tokenStart),kind:i,left:t,leftComparison:o,middle:n,rightComparison:r,right:a}}function Nb(i){this.token(21,"("),this.node(i.left),this.tokenize(i.leftComparison),this.node(i.middle),i.right&&(this.tokenize(i.rightComparison),this.node(i.right)),this.token(22,")")}var el={};_(el,{generate:()=>Hb,name:()=>Ib,parse:()=>Qs,structure:()=>Db,walkContext:()=>Ub});var Ib="Function",Ub="function",Db={name:String,children:[[]]};function Qs(i,e){let t=this.tokenStart,o=this.consumeFunctionName(),n=o.toLowerCase(),r;return r=e.hasOwnProperty(n)?e[n].call(this,e):i.call(this,e),this.eof||this.eat(22),{type:"Function",loc:this.getLocation(t,this.tokenStart),name:o,children:r}}function Hb(i){this.token(2,i.name+"("),this.children(i),this.token(22,")")}var il={};_(il,{generate:()=>jb,name:()=>Wb,parse:()=>tl,structure:()=>Bb});var Wb="GeneralEnclosed",Bb={kind:String,function:[String,null],children:[[]]};function tl(i){let e=this.tokenStart,t=null;this.tokenType===2?t=this.consumeFunctionName():this.eat(21);let o=this.parseWithFallback(()=>{let n=this.tokenIndex,r=this.readSequence(this.scope.Value);return this.eof===!1&&this.isBalanceEdge(n)===!1&&this.error(),r},()=>this.createSingleNodeList(this.Raw(null,!1)));return this.eof||this.eat(22),{type:"GeneralEnclosed",loc:this.getLocation(e,this.tokenStart),kind:i,function:t,children:o}}function jb(i){i.function?this.token(2,i.function+"("):this.token(21,"("),this.children(i),this.token(22,")")}var nl={};_(nl,{generate:()=>Yb,name:()=>Vb,parse:()=>ol,structure:()=>Kb,xxx:()=>Gb});var Gb="XXX",Vb="Hash",Kb={value:String};function ol(){let i=this.tokenStart;return this.eat(4),{type:"Hash",loc:this.getLocation(i,this.tokenStart),value:this.substrToCursor(i+1)}}function Yb(i){this.token(4,"#"+i.value)}var al={};_(al,{generate:()=>$b,name:()=>Xb,parse:()=>rl,structure:()=>qb});var Xb="Identifier",qb={name:String};function rl(){return{type:"Identifier",loc:this.getLocation(this.tokenStart,this.tokenEnd),name:this.consume(1)}}function $b(i){this.token(1,i.name)}var ll={};_(ll,{generate:()=>Qb,name:()=>Jb,parse:()=>sl,structure:()=>Zb});var Jb="IdSelector",Zb={name:String};function sl(){let i=this.tokenStart;return this.eat(4),{type:"IdSelector",loc:this.getLocation(i,this.tokenStart),name:this.substrToCursor(i+1)}}function Qb(i){this.token(9,"#"+i.name)}var hl={};_(hl,{generate:()=>o_,name:()=>t_,parse:()=>cl,structure:()=>i_});var e_=46,t_="Layer",i_={name:String};function cl(){let i=this.tokenStart,e=this.consume(1);for(;this.isDelim(e_);)this.eat(9),e+="."+this.consume(1);return{type:"Layer",loc:this.getLocation(i,this.tokenStart),name:e}}function o_(i){this.tokenize(i.name)}var ul={};_(ul,{generate:()=>a_,name:()=>n_,parse:()=>dl,structure:()=>r_});var n_="LayerList",r_={children:[["Layer"]]};function dl(){let i=this.createList();for(this.skipSC();!this.eof&&(i.push(this.Layer()),this.lookupTypeNonSC(0)===18);)this.skipSC(),this.next(),this.skipSC();return{type:"LayerList",loc:this.getLocationFromList(i),children:i}}function a_(i){this.children(i,()=>this.token(18,","))}var pl={};_(pl,{generate:()=>c_,name:()=>s_,parse:()=>ml,structure:()=>l_});var s_="MediaQuery",l_={modifier:[String,null],mediaType:[String,null],condition:["Condition",null]};function ml(){let i=this.tokenStart,e=null,t=null,o=null;if(this.skipSC(),this.tokenType===1&&this.lookupTypeNonSC(1)!==21){let n=this.consume(1),r=n.toLowerCase();switch(r==="not"||r==="only"?(this.skipSC(),e=r,t=this.consume(1)):t=n,this.lookupTypeNonSC(0)){case 1:{this.skipSC(),this.eatIdent("and"),o=this.Condition("media");break}case 23:case 17:case 18:case 0:break;default:this.error("Identifier or parenthesis is expected")}}else switch(this.tokenType){case 1:case 21:case 2:{o=this.Condition("media");break}case 23:case 17:case 0:break;default:this.error("Identifier or parenthesis is expected")}return{type:"MediaQuery",loc:this.getLocation(i,this.tokenStart),modifier:e,mediaType:t,condition:o}}function c_(i){i.mediaType?(i.modifier&&this.token(1,i.modifier),this.token(1,i.mediaType),i.condition&&(this.token(1,"and"),this.node(i.condition))):i.condition&&this.node(i.condition)}var fl={};_(fl,{generate:()=>u_,name:()=>h_,parse:()=>gl,structure:()=>d_});var h_="MediaQueryList",d_={children:[["MediaQuery"]]};function gl(){let i=this.createList();for(this.skipSC();!this.eof&&(i.push(this.MediaQuery()),this.tokenType===18);)this.next();return{type:"MediaQueryList",loc:this.getLocationFromList(i),children:i}}function u_(i){this.children(i,()=>this.token(18,","))}var Sl={};_(Sl,{generate:()=>f_,name:()=>p_,parse:()=>yl,structure:()=>g_});var m_=38,p_="NestingSelector",g_={};function yl(){let i=this.tokenStart;return this.eatDelim(m_),{type:"NestingSelector",loc:this.getLocation(i,this.tokenStart)}}function f_(){this.token(9,"&")}var _l={};_(_l,{generate:()=>b_,name:()=>y_,parse:()=>bl,structure:()=>S_});var y_="Nth",S_={nth:["AnPlusB","Identifier"],selector:["SelectorList",null]};function bl(){this.skipSC();let i=this.tokenStart,e=i,t=null,o;return this.lookupValue(0,"odd")||this.lookupValue(0,"even")?o=this.Identifier():o=this.AnPlusB(),e=this.tokenStart,this.skipSC(),this.lookupValue(0,"of")&&(this.next(),t=this.SelectorList(),e=this.tokenStart),{type:"Nth",loc:this.getLocation(i,e),nth:o,selector:t}}function b_(i){this.node(i.nth),i.selector!==null&&(this.token(1,"of"),this.node(i.selector))}var wl={};_(wl,{generate:()=>w_,name:()=>__,parse:()=>vl,structure:()=>v_});var __="Number",v_={value:String};function vl(){return{type:"Number",loc:this.getLocation(this.tokenStart,this.tokenEnd),value:this.consume(10)}}function w_(i){this.token(10,i.value)}var kl={};_(kl,{generate:()=>C_,name:()=>x_,parse:()=>xl,structure:()=>k_});var x_="Operator",k_={value:String};function xl(){let i=this.tokenStart;return this.next(),{type:"Operator",loc:this.getLocation(i,this.tokenStart),value:this.substrToCursor(i)}}function C_(i){this.tokenize(i.value)}var Rl={};_(Rl,{generate:()=>E_,name:()=>R_,parse:()=>Cl,structure:()=>P_});var R_="Parentheses",P_={children:[[]]};function Cl(i,e){let t=this.tokenStart,o=null;return this.eat(21),o=i.call(this,e),this.eof||this.eat(22),{type:"Parentheses",loc:this.getLocation(t,this.tokenStart),children:o}}function E_(i){this.token(21,"("),this.children(i),this.token(22,")")}var El={};_(El,{generate:()=>z_,name:()=>T_,parse:()=>Pl,structure:()=>F_});var T_="Percentage",F_={value:String};function Pl(){return{type:"Percentage",loc:this.getLocation(this.tokenStart,this.tokenEnd),value:this.consumeNumber(11)}}function z_(i){this.token(11,i.value+"%")}var Fl={};_(Fl,{generate:()=>M_,name:()=>L_,parse:()=>Tl,structure:()=>A_,walkContext:()=>O_});var L_="PseudoClassSelector",O_="function",A_={name:String,children:[["Raw"],null]};function Tl(){let i=this.tokenStart,e=null,t,o;return this.eat(16),this.tokenType===2?(t=this.consumeFunctionName(),o=t.toLowerCase(),this.lookupNonWSType(0)==22?e=this.createList():hasOwnProperty.call(this.pseudo,o)?(this.skipSC(),e=this.pseudo[o].call(this),this.skipSC()):(e=this.createList(),e.push(this.Raw(null,!1))),this.eat(22)):t=this.consume(1),{type:"PseudoClassSelector",loc:this.getLocation(i,this.tokenStart),name:t,children:e}}function M_(i){this.token(16,":"),i.children===null?this.token(1,i.name):(this.token(2,i.name+"("),this.children(i),this.token(22,")"))}var Ll={};_(Ll,{generate:()=>D_,name:()=>N_,parse:()=>zl,structure:()=>U_,walkContext:()=>I_});var N_="PseudoElementSelector",I_="function",U_={name:String,children:[["Raw"],null]};function zl(){let i=this.tokenStart,e=null,t,o;return this.eat(16),this.eat(16),this.tokenType===2?(t=this.consumeFunctionName(),o=t.toLowerCase(),this.lookupNonWSType(0)==22?e=this.createList():hasOwnProperty.call(this.pseudo,o)?(this.skipSC(),e=this.pseudo[o].call(this),this.skipSC()):(e=this.createList(),e.push(this.Raw(null,!1))),this.eat(22)):t=this.consume(1),{type:"PseudoElementSelector",loc:this.getLocation(i,this.tokenStart),name:t,children:e}}function D_(i){this.token(16,":"),this.token(16,":"),i.children===null?this.token(1,i.name):(this.token(2,i.name+"("),this.children(i),this.token(22,")"))}var Al={};_(Al,{generate:()=>B_,name:()=>H_,parse:()=>Ol,structure:()=>W_});var wm=47;function xm(){switch(this.skipSC(),this.tokenType){case 10:return this.Number();case 2:return this.Function(this.readSequence,this.scope.Value);default:this.error("Number of function is expected")}}var H_="Ratio",W_={left:["Number","Function"],right:["Number","Function",null]};function Ol(){let i=this.tokenStart,e=xm.call(this),t=null;return this.skipSC(),this.isDelim(wm)&&(this.eatDelim(wm),t=xm.call(this)),{type:"Ratio",loc:this.getLocation(i,this.tokenStart),left:e,right:t}}function B_(i){this.node(i.left),this.token(9,"/"),i.right?this.node(i.right):this.node(10,1)}var Nl={};_(Nl,{generate:()=>K_,name:()=>G_,parse:()=>Ml,structure:()=>V_});function j_(){return this.tokenIndex>0&&this.lookupType(-1)===13?this.tokenIndex>1?this.getTokenStart(this.tokenIndex-1):this.firstCharOffset:this.tokenStart}var G_="Raw",V_={value:String};function Ml(i,e){let t=this.getTokenStart(this.tokenIndex),o;return this.skipUntilBalanced(this.tokenIndex,i||this.consumeUntilBalanceEnd),e&&this.tokenStart>t?o=j_.call(this):o=this.tokenStart,{type:"Raw",loc:this.getLocation(t,o),value:this.substring(t,o)}}function K_(i){this.tokenize(i.value)}var Ul={};_(Ul,{generate:()=>J_,name:()=>X_,parse:()=>Il,structure:()=>$_,walkContext:()=>q_});function km(){return this.Raw(this.consumeUntilLeftCurlyBracket,!0)}function Y_(){let i=this.SelectorList();return i.type!=="Raw"&&this.eof===!1&&this.tokenType!==23&&this.error(),i}var X_="Rule",q_="rule",$_={prelude:["SelectorList","Raw"],block:["Block"]};function Il(){let i=this.tokenIndex,e=this.tokenStart,t,o;return this.parseRulePrelude?t=this.parseWithFallback(Y_,km):t=km.call(this,i),o=this.Block(!0),{type:"Rule",loc:this.getLocation(e,this.tokenStart),prelude:t,block:o}}function J_(i){this.node(i.prelude),this.node(i.block)}var Hl={};_(Hl,{generate:()=>ev,name:()=>Z_,parse:()=>Dl,structure:()=>Q_});var Z_="Scope",Q_={root:["SelectorList","Raw",null],limit:["SelectorList","Raw",null]};function Dl(){let i=null,e=null;this.skipSC();let t=this.tokenStart;return this.tokenType===21&&(this.next(),this.skipSC(),i=this.parseWithFallback(this.SelectorList,()=>this.Raw(!1,!0)),this.skipSC(),this.eat(22)),this.lookupNonWSType(0)===1&&(this.skipSC(),this.eatIdent("to"),this.skipSC(),this.eat(21),this.skipSC(),e=this.parseWithFallback(this.SelectorList,()=>this.Raw(!1,!0)),this.skipSC(),this.eat(22)),{type:"Scope",loc:this.getLocation(t,this.tokenStart),root:i,limit:e}}function ev(i){i.root&&(this.token(21,"("),this.node(i.root),this.token(22,")")),i.limit&&(this.token(1,"to"),this.token(21,"("),this.node(i.limit),this.token(22,")"))}var Bl={};_(Bl,{generate:()=>ov,name:()=>tv,parse:()=>Wl,structure:()=>iv});var tv="Selector",iv={children:[["TypeSelector","IdSelector","ClassSelector","AttributeSelector","PseudoClassSelector","PseudoElementSelector","Combinator"]]};function Wl(){let i=this.readSequence(this.scope.Selector);return this.getFirstListNode(i)===null&&this.error("Selector is expected"),{type:"Selector",loc:this.getLocationFromList(i),children:i}}function ov(i){this.children(i)}var Gl={};_(Gl,{generate:()=>sv,name:()=>nv,parse:()=>jl,structure:()=>av,walkContext:()=>rv});var nv="SelectorList",rv="selector",av={children:[["Selector","Raw"]]};function jl(){let i=this.createList();for(;!this.eof;){if(i.push(this.Selector()),this.tokenType===18){this.next();continue}break}return{type:"SelectorList",loc:this.getLocationFromList(i),children:i}}function sv(i){this.children(i,()=>this.token(18,","))}var Xl={};_(Xl,{generate:()=>hv,name:()=>lv,parse:()=>Yl,structure:()=>cv});var gr={};_(gr,{decode:()=>zo,encode:()=>Kl});var Vl=92,Cm=34,Rm=39;function zo(i){let e=i.length,t=i.charCodeAt(0),o=t===Cm||t===Rm?1:0,n=o===1&&e>1&&i.charCodeAt(e-1)===t?e-2:e-1,r="";for(let a=o;a<=n;a++){let s=i.charCodeAt(a);if(s===Vl){if(a===n){a!==e-1&&(r=i.substr(a+1));break}if(s=i.charCodeAt(++a),_e(Vl,s)){let c=a-1,l=Xe(i,c);a=l-1,r+=Li(i.substring(c+1,l))}else s===13&&i.charCodeAt(a+1)===10&&a++}else r+=i[a]}return r}function Kl(i,e){let t=e?"'":'"',o=e?Rm:Cm,n="",r=!1;for(let a=0;a<i.length;a++){let s=i.charCodeAt(a);if(s===0){n+="\uFFFD";continue}if(s<=31||s===127){n+="\\"+s.toString(16),r=!0;continue}s===o||s===Vl?(n+="\\"+i.charAt(a),r=!1):(r&&(Ne(s)||nt(s))&&(n+=" "),n+=i.charAt(a),r=!1)}return t+n+t}var lv="String",cv={value:String};function Yl(){return{type:"String",loc:this.getLocation(this.tokenStart,this.tokenEnd),value:zo(this.consume(5))}}function hv(i){this.token(5,Kl(i.value))}var $l={};_($l,{generate:()=>gv,name:()=>uv,parse:()=>ql,structure:()=>pv,walkContext:()=>mv});var dv=33;function Pm(){return this.Raw(null,!1)}var uv="StyleSheet",mv="stylesheet",pv={children:[["Comment","CDO","CDC","Atrule","Rule","Raw"]]};function ql(){let i=this.tokenStart,e=this.createList(),t;for(;!this.eof;){switch(this.tokenType){case 13:this.next();continue;case 25:if(this.charCodeAt(this.tokenStart+2)!==dv){this.next();continue}t=this.Comment();break;case 14:t=this.CDO();break;case 15:t=this.CDC();break;case 3:t=this.parseWithFallback(this.Atrule,Pm);break;default:t=this.parseWithFallback(this.Rule,Pm)}e.push(t)}return{type:"StyleSheet",loc:this.getLocation(i,this.tokenStart),children:e}}function gv(i){this.children(i)}var Zl={};_(Zl,{generate:()=>Sv,name:()=>fv,parse:()=>Jl,structure:()=>yv});var fv="SupportsDeclaration",yv={declaration:"Declaration"};function Jl(){let i=this.tokenStart;this.eat(21),this.skipSC();let e=this.Declaration();return this.eof||this.eat(22),{type:"SupportsDeclaration",loc:this.getLocation(i,this.tokenStart),declaration:e}}function Sv(i){this.token(21,"("),this.node(i.declaration),this.token(22,")")}var tc={};_(tc,{generate:()=>wv,name:()=>_v,parse:()=>ec,structure:()=>vv});var bv=42,Em=124;function Ql(){this.tokenType!==1&&this.isDelim(bv)===!1&&this.error("Identifier or asterisk is expected"),this.next()}var _v="TypeSelector",vv={name:String};function ec(){let i=this.tokenStart;return this.isDelim(Em)?(this.next(),Ql.call(this)):(Ql.call(this),this.isDelim(Em)&&(this.next(),Ql.call(this))),{type:"TypeSelector",loc:this.getLocation(i,this.tokenStart),name:this.substrToCursor(i)}}function wv(i){this.tokenize(i.name)}var nc={};_(nc,{generate:()=>Pv,name:()=>Cv,parse:()=>oc,structure:()=>Rv});var Tm=43,Fm=45,ic=63;function Lo(i,e){let t=0;for(let o=this.tokenStart+i;o<this.tokenEnd;o++){let n=this.charCodeAt(o);if(n===Fm&&e&&t!==0)return Lo.call(this,i+t+1,!1),-1;Ne(n)||this.error(e&&t!==0?"Hyphen minus"+(t<6?" or hex digit":"")+" is expected":t<6?"Hex digit is expected":"Unexpected input",o),++t>6&&this.error("Too many hex digits",o)}return this.next(),t}function fr(i){let e=0;for(;this.isDelim(ic);)++e>i&&this.error("Too many question marks"),this.next()}function xv(i){this.charCodeAt(this.tokenStart)!==i&&this.error((i===Tm?"Plus sign":"Hyphen minus")+" is expected")}function kv(){let i=0;switch(this.tokenType){case 10:if(i=Lo.call(this,1,!0),this.isDelim(ic)){fr.call(this,6-i);break}if(this.tokenType===12||this.tokenType===10){xv.call(this,Fm),Lo.call(this,1,!1);break}break;case 12:i=Lo.call(this,1,!0),i>0&&fr.call(this,6-i);break;default:if(this.eatDelim(Tm),this.tokenType===1){i=Lo.call(this,0,!0),i>0&&fr.call(this,6-i);break}if(this.isDelim(ic)){this.next(),fr.call(this,5);break}this.error("Hex digit or question mark is expected")}}var Cv="UnicodeRange",Rv={value:String};function oc(){let i=this.tokenStart;return this.eatIdent("u"),kv.call(this),{type:"UnicodeRange",loc:this.getLocation(i,this.tokenStart),value:this.substrToCursor(i)}}function Pv(i){this.tokenize(i.value)}var cc={};_(cc,{generate:()=>Av,name:()=>Lv,parse:()=>lc,structure:()=>Ov});var yr={};_(yr,{decode:()=>ac,encode:()=>sc});var Ev=32,rc=92,Tv=34,Fv=39,zv=40,zm=41;function ac(i){let e=i.length,t=4,o=i.charCodeAt(e-1)===zm?e-2:e-1,n="";for(;t<o&&nt(i.charCodeAt(t));)t++;for(;t<o&&nt(i.charCodeAt(o));)o--;for(let r=t;r<=o;r++){let a=i.charCodeAt(r);if(a===rc){if(r===o){r!==e-1&&(n=i.substr(r+1));break}if(a=i.charCodeAt(++r),_e(rc,a)){let s=r-1,c=Xe(i,s);r=c-1,n+=Li(i.substring(s+1,c))}else a===13&&i.charCodeAt(r+1)===10&&r++}else n+=i[r]}return n}function sc(i){let e="",t=!1;for(let o=0;o<i.length;o++){let n=i.charCodeAt(o);if(n===0){e+="\uFFFD";continue}if(n<=31||n===127){e+="\\"+n.toString(16),t=!0;continue}n===Ev||n===rc||n===Tv||n===Fv||n===zv||n===zm?(e+="\\"+i.charAt(o),t=!1):(t&&Ne(n)&&(e+=" "),e+=i.charAt(o),t=!1)}return"url("+e+")"}var Lv="Url",Ov={value:String};function lc(){let i=this.tokenStart,e;switch(this.tokenType){case 7:e=ac(this.consume(7));break;case 2:this.cmpStr(this.tokenStart,this.tokenEnd,"url(")||this.error("Function name must be `url`"),this.eat(2),this.skipSC(),e=zo(this.consume(5)),this.skipSC(),this.eof||this.eat(22);break;default:this.error("Url or Function is expected")}return{type:"Url",loc:this.getLocation(i,this.tokenStart),value:e}}function Av(i){this.token(7,sc(i.value))}var dc={};_(dc,{generate:()=>Iv,name:()=>Mv,parse:()=>hc,structure:()=>Nv});var Mv="Value",Nv={children:[[]]};function hc(){let i=this.tokenStart,e=this.readSequence(this.scope.Value);return{type:"Value",loc:this.getLocation(i,this.tokenStart),children:e}}function Iv(i){this.children(i)}var mc={};_(mc,{generate:()=>Wv,name:()=>Dv,parse:()=>uc,structure:()=>Hv});var Uv=Object.freeze({type:"WhiteSpace",loc:null,value:" "}),Dv="WhiteSpace",Hv={value:String};function uc(){return this.eat(13),Uv}function Wv(i){this.token(13,i.value)}var Lm={generic:!0,cssWideKeywords:Wi,...cm,node:Oo};var pc={};_(pc,{AtrulePrelude:()=>Am,Selector:()=>Nm,Value:()=>Hm});var Bv=35,jv=42,Om=43,Gv=45,Vv=47,Kv=117;function Ao(i){switch(this.tokenType){case 4:return this.Hash();case 18:return this.Operator();case 21:return this.Parentheses(this.readSequence,i.recognizer);case 19:return this.Brackets(this.readSequence,i.recognizer);case 5:return this.String();case 12:return this.Dimension();case 11:return this.Percentage();case 10:return this.Number();case 2:return this.cmpStr(this.tokenStart,this.tokenEnd,"url(")?this.Url():this.Function(this.readSequence,i.recognizer);case 7:return this.Url();case 1:return this.cmpChar(this.tokenStart,Kv)&&this.cmpChar(this.tokenStart+1,Om)?this.UnicodeRange():this.Identifier();case 9:{let e=this.charCodeAt(this.tokenStart);if(e===Vv||e===jv||e===Om||e===Gv)return this.Operator();e===Bv&&this.error("Hex or identifier is expected",this.tokenStart+1);break}}}var Am={getNode:Ao};var Yv=35,Xv=38,qv=42,$v=43,Jv=47,Mm=46,Zv=62,Qv=124,ew=126;function tw(i,e){e.last!==null&&e.last.type!=="Combinator"&&i!==null&&i.type!=="Combinator"&&e.push({type:"Combinator",loc:null,name:" "})}function iw(){switch(this.tokenType){case 19:return this.AttributeSelector();case 4:return this.IdSelector();case 16:return this.lookupType(1)===16?this.PseudoElementSelector():this.PseudoClassSelector();case 1:return this.TypeSelector();case 10:case 11:return this.Percentage();case 12:this.charCodeAt(this.tokenStart)===Mm&&this.error("Identifier is expected",this.tokenStart+1);break;case 9:{switch(this.charCodeAt(this.tokenStart)){case $v:case Zv:case ew:case Jv:return this.Combinator();case Mm:return this.ClassSelector();case qv:case Qv:return this.TypeSelector();case Yv:return this.IdSelector();case Xv:return this.NestingSelector()}break}}}var Nm={onWhiteSpace:tw,getNode:iw};function Im(){return this.createSingleNodeList(this.Raw(null,!1))}function Um(){let i=this.createList();if(this.skipSC(),i.push(this.Identifier()),this.skipSC(),this.tokenType===18){i.push(this.Operator());let e=this.tokenIndex,t=this.parseCustomProperty?this.Value(null):this.Raw(this.consumeUntilExclamationMarkOrSemicolon,!1);if(t.type==="Value"&&t.children.isEmpty){for(let o=e-this.tokenIndex;o<=0;o++)if(this.lookupType(o)===13){t.children.appendData({type:"WhiteSpace",loc:null,value:" "});break}}i.push(t)}return i}function Dm(i){return i!==null&&i.type==="Operator"&&(i.value[i.value.length-1]==="-"||i.value[i.value.length-1]==="+")}var Hm={getNode:Ao,onWhiteSpace(i,e){Dm(i)&&(i.value=" "+i.value),Dm(e.last)&&(e.last.value+=" ")},expression:Im,var:Um};var ow=new Set(["none","and","not","or"]),Wm={parse:{prelude(){let i=this.createList();if(this.tokenType===1){let e=this.substring(this.tokenStart,this.tokenEnd);ow.has(e.toLowerCase())||i.push(this.Identifier())}return i.push(this.Condition("container")),i},block(i=!1){return this.Block(i)}}};var Bm={parse:{prelude:null,block(){return this.Block(!0)}}};function gc(i,e){return this.parseWithFallback(()=>{try{return i.call(this)}finally{this.skipSC(),this.lookupNonWSType(0)!==22&&this.error()}},e||(()=>this.Raw(null,!0)))}var jm={layer(){this.skipSC();let i=this.createList(),e=gc.call(this,this.Layer);return(e.type!=="Raw"||e.value!=="")&&i.push(e),i},supports(){this.skipSC();let i=this.createList(),e=gc.call(this,this.Declaration,()=>gc.call(this,()=>this.Condition("supports")));return(e.type!=="Raw"||e.value!=="")&&i.push(e),i}},Gm={parse:{prelude(){let i=this.createList();switch(this.tokenType){case 5:i.push(this.String());break;case 7:case 2:i.push(this.Url());break;default:this.error("String or url() is expected")}return this.skipSC(),this.tokenType===1&&this.cmpStr(this.tokenStart,this.tokenEnd,"layer")?i.push(this.Identifier()):this.tokenType===2&&this.cmpStr(this.tokenStart,this.tokenEnd,"layer(")&&i.push(this.Function(null,jm)),this.skipSC(),this.tokenType===2&&this.cmpStr(this.tokenStart,this.tokenEnd,"supports(")&&i.push(this.Function(null,jm)),(this.lookupNonWSType(0)===1||this.lookupNonWSType(0)===21)&&i.push(this.MediaQueryList()),i},block:null}};var Vm={parse:{prelude(){return this.createSingleNodeList(this.LayerList())},block(){return this.Block(!1)}}};var Km={parse:{prelude(){return this.createSingleNodeList(this.MediaQueryList())},block(i=!1){return this.Block(i)}}};var Ym={parse:{prelude(){return this.createSingleNodeList(this.SelectorList())},block(){return this.Block(!0)}}};var Xm={parse:{prelude(){return this.createSingleNodeList(this.SelectorList())},block(){return this.Block(!0)}}};var qm={parse:{prelude(){return this.createSingleNodeList(this.Scope())},block(i=!1){return this.Block(i)}}};var $m={parse:{prelude:null,block(i=!1){return this.Block(i)}}};var Jm={parse:{prelude(){return this.createSingleNodeList(this.Condition("supports"))},block(i=!1){return this.Block(i)}}};var Zm={container:Wm,"font-face":Bm,import:Gm,layer:Vm,media:Km,nest:Ym,page:Xm,scope:qm,"starting-style":$m,supports:Jm};function Qm(){let i=this.createList();this.skipSC();e:for(;!this.eof;){switch(this.tokenType){case 1:i.push(this.Identifier());break;case 5:i.push(this.String());break;case 18:i.push(this.Operator());break;case 22:break e;default:this.error("Identifier, string or comma is expected")}this.skipSC()}return i}var li={parse(){return this.createSingleNodeList(this.SelectorList())}},fc={parse(){return this.createSingleNodeList(this.Selector())}},nw={parse(){return this.createSingleNodeList(this.Identifier())}},rw={parse:Qm},Sr={parse(){return this.createSingleNodeList(this.Nth())}},ep={dir:nw,has:li,lang:rw,matches:li,is:li,"-moz-any":li,"-webkit-any":li,where:li,not:li,"nth-child":Sr,"nth-last-child":Sr,"nth-last-of-type":Sr,"nth-of-type":Sr,slotted:fc,host:fc,"host-context":fc};var yc={};_(yc,{AnPlusB:()=>ps,Atrule:()=>fs,AtrulePrelude:()=>Ss,AttributeSelector:()=>vs,Block:()=>xs,Brackets:()=>Cs,CDC:()=>Ps,CDO:()=>Ts,ClassSelector:()=>zs,Combinator:()=>Os,Comment:()=>Ms,Condition:()=>Is,Declaration:()=>Ds,DeclarationList:()=>Bs,Dimension:()=>Gs,Feature:()=>Ks,FeatureFunction:()=>Xs,FeatureRange:()=>Js,Function:()=>Qs,GeneralEnclosed:()=>tl,Hash:()=>ol,IdSelector:()=>sl,Identifier:()=>rl,Layer:()=>cl,LayerList:()=>dl,MediaQuery:()=>ml,MediaQueryList:()=>gl,NestingSelector:()=>yl,Nth:()=>bl,Number:()=>vl,Operator:()=>xl,Parentheses:()=>Cl,Percentage:()=>Pl,PseudoClassSelector:()=>Tl,PseudoElementSelector:()=>zl,Ratio:()=>Ol,Raw:()=>Ml,Rule:()=>Il,Scope:()=>Dl,Selector:()=>Wl,SelectorList:()=>jl,String:()=>Yl,StyleSheet:()=>ql,SupportsDeclaration:()=>Jl,TypeSelector:()=>ec,UnicodeRange:()=>oc,Url:()=>lc,Value:()=>hc,WhiteSpace:()=>uc});var tp={parseContext:{default:"StyleSheet",stylesheet:"StyleSheet",atrule:"Atrule",atrulePrelude(i){return this.AtrulePrelude(i.atrule?String(i.atrule):null)},mediaQueryList:"MediaQueryList",mediaQuery:"MediaQuery",condition(i){return this.Condition(i.kind)},rule:"Rule",selectorList:"SelectorList",selector:"Selector",block(){return this.Block(!0)},declarationList:"DeclarationList",declaration:"Declaration",value:"Value"},features:{supports:{selector(){return this.Selector()}},container:{style(){return this.Declaration()}}},scope:pc,atrule:Zm,pseudo:ep,node:yc};var ip={node:Oo};var op=dr({...Lm,...tp,...ip});var aw="3.2.1";function br(i){let e={};for(let t of Object.keys(i)){let o=i[t];o&&(Array.isArray(o)||o instanceof pe?o=o.map(br):o.constructor===Object&&(o=br(o))),e[t]=o}return e}var Sc={};_(Sc,{decode:()=>sw,encode:()=>lw});var np=92;function sw(i){let e=i.length-1,t="";for(let o=0;o<i.length;o++){let n=i.charCodeAt(o);if(n===np){if(o===e)break;if(n=i.charCodeAt(++o),_e(np,n)){let r=o-1,a=Xe(i,r);o=a-1,t+=Li(i.substring(r+1,a))}else n===13&&i.charCodeAt(o+1)===10&&o++}else t+=i[o]}return t}function lw(i){let e="";if(i.length===1&&i.charCodeAt(0)===45)return"\\-";for(let t=0;t<i.length;t++){let o=i.charCodeAt(t);if(o===0){e+="\uFFFD";continue}if(o<=31||o===127||o>=48&&o<=57&&(t===0||t===1&&i.charCodeAt(0)===45)){e+="\\"+o.toString(16)+" ";continue}Ti(o)?e+=i.charAt(t):e+="\\"+i.charAt(t)}return e}var{tokenize:cw,parse:hw,generate:dw,lexer:uw,createLexer:mw,walk:pw,find:gw,findLast:fw,findAll:yw,toPlainObject:Sw,fromPlainObject:bw,fork:_w}=op;export{An as EpubNavigator,De as Link,B as Locator,Wo as Manifest,jo as Publication,Io as Resource,rp as css,og as setScriptNonce};
