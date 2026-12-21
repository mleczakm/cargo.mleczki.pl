// Run from the repository root with Node, sharp and opentype.js (see README).
const fs = require('node:fs');
const sharp = require('sharp');
const opentype = require('opentype.js');
const dir = 'web/static/brand/';
const font = opentype.loadSync(dir + 'nunito-black.ttf');
const green = '#064E3B', cream = '#FFF6E5', gold = '#FFCB21';
const svg = (width,height,content) => `<svg xmlns="http://www.w3.org/2000/svg" width="${width}" height="${height}" viewBox="0 0 ${width} ${height}">\n${content}\n</svg>\n`;
const save = (path, data) => fs.writeFileSync(path, data);
const png = (path, data, width) => sharp(Buffer.from(data), {density: 288}).resize(width).png({palette:true, quality:100}).toFile(path);
const rect = color => `<rect width="100%" height="100%" fill="${color}"/>`;
function label(text,x,y,w,color,spacing=-.035) {
  const path = font.getPath(text,0,0,100,{kerning:true,letterSpacing:spacing});
  const box = path.getBoundingBox();
  return `<path fill="${color}" transform="translate(${x} ${y}) scale(${(w/(box.x2-box.x1)).toFixed(5)}) translate(${-box.x1} 0)" d="${path.toPathData(2)}"/>`;
}
// Coordinates in a 200 × 112 drawing. Both wheels touch the same baseline.
function mark(ink,sun=gold,small=false) {
  return `<g id="rower" fill="none" stroke="${ink}" stroke-width="${small?13:10}" stroke-linecap="round" stroke-linejoin="round">
  <circle cx="35" cy="76" r="28"/><circle cx="173" cy="84" r="20"/>
  <path d="M35 76L57 39M35 76H74L86 91H143L163 57L173 84M74 76L50 24M38 24H63M102 91L85 30L96 12H76"/>
  <path fill="${ink}" stroke-width="6" d="M88 37L167 49Q170 49 168 53L151 74Q149 76 146 76H100Z"/>
</g>
<g id="slonce" transform="translate(134 38) rotate(9)" fill="${sun}">
  <path d="M-21 0a21 21 0 0 1 42 0Z"/>
  <path d="${small?'M-33 -12l-7 -4M0 -30v-3M33 -12l7 -4':'M-30 -8l-7 -2M-18 -24l-4 -6M0 -30v-4M18 -24l4 -6M30 -8l7 -2'}" fill="none" stroke="${sun}" stroke-width="${small?9:7}" stroke-linecap="round"/>
</g>`;
}
const symbol = (x,y,w,ink=cream,small=false) => `<g transform="translate(${x} ${y}) scale(${w/200})">${mark(ink,gold,small)}</g>`;
const icon = (w,small=false) => svg(256,256,rect(green)+symbol((256-w)/2,128-w*.28,w,cream,small));
const logo = (ink) => svg(680,112,mark(ink)+label('Cargo Mleczki',218,80,459,ink));
async function build() {
  for (const [file,color] of [['logo',green],['logo-jasne',cream]]) {
    save(dir+file+'.svg',logo(color));
    await png(dir+file+'.png',logo(color),2040);
  }
  save(dir+'znak.svg',svg(200,112,mark(green)));
  save(dir+'znak-jasny.svg',svg(200,112,mark(cream)));
  save(dir+'mono.svg',svg(200,112,mark('#000','#000')));
  save('web/static/logo-icon-rounded.svg',icon(202));
  for (const name of ['apple-touch-icon','android-icon-512','favicon-32','favicon-16']) {
    save('web/static/'+name+'.svg',name.startsWith('fav')?icon(230,true):icon(202));
  }
  for(const [name,size] of [['icon-192',192],['icon-512',512],['icon-maskable-512',512],['apple-touch-icon-180',180]]) {
    await png('web/static/icons/'+name+'.png',icon(name.includes('maskable')?180:206),size);
  }
  await png('web/static/icons/badge-96.png',svg(200,200,`<g transform="translate(0 44)">${mark('#fff','#fff')}</g>`),96);
  await png(dir+'avatar.png',icon(194),1080);
  await png('internal/og/mark.png',svg(200,112,mark(cream)),400);
  await png('internal/og/mark-dark.png',svg(200,112,mark(green)),400);
  await campaigns();
}

async function campaigns() {
  const title = ['Cała ekipa', 'na pokład!'];
  const domain = 'cargo.mleczki.pl';
  const lines = (x,y,w,gap,words,color) => words.map((word,i) =>
    label(word,x,y+i*gap,w,color)).join('');
  const underline = '<path d="M288 518Q488 483 799 508" stroke="'+gold+'" fill="none" stroke-width="14" stroke-linecap="round"/>';
  const overlay = (w,h,parts) => ({input: Buffer.from(svg(w,h,parts)),top:0,left:0});
  const artwork = sharp(dir+'radzymin.webp');
  const cover = label("Ruszamy",302,308,496,green) + label("z Radzymina.",302,433,637,green);
  await artwork.resize(1980,792).composite([overlay(1980,792,cover)])
    .jpeg({quality:90,mozjpeg:true}).toFile(dir+'facebook.jpg');
  const top = symbol(68,45,158)+label('Cargo Mleczki',242,112,412,cream);
  const post = rect(green)+top+lines(68,313,740,151,title,cream)+underline+
    label(domain,68,1274,472,gold)+label('Radzymin',765,1274,244,cream);
  const photo = await sharp(dir+'piknik.webp').resize(1080,620).png().toBuffer();
  await sharp(Buffer.from(svg(1080,1350,post))).composite([{input:photo,top:565,left:0}])
    .jpeg({quality:90,mozjpeg:true}).toFile(dir+'post.jpg');
  const vertical = rect(green)+symbol(330,365,420)+label('Cargo Mleczki',202,738,676,cream)+
    lines(144,1008,792,159,title,cream)+'<g transform="translate(0 705)">'+underline+'</g>'+
    label(domain,190,1430,700,gold);
  const horizontal = rect(green)+symbol(167,300,526)+label('Cargo Mleczki',110,735,640,cream)+
    lines(910,454,810,164,title,cream)+label(domain,910,813,615,gold);
  for (const [file,w,h,body] of [['final-9x16',1080,1920,vertical],['final-16x9',1920,1080,horizontal]]) {
    save('brand/'+file+'.svg',svg(w,h,body));
    await sharp(Buffer.from(svg(w,h,body))).png({palette:true}).toFile(dir+file+'.png');
  }
  const corner = '<rect width="440" height="100" rx="50" fill="'+green+'"/>'+symbol(24,18,112)+label(domain,152,64,256,cream);
  await png(dir+'podpis.png',svg(440,100,corner),880);
}
build().catch(error => { console.error(error); process.exitCode = 1; });
