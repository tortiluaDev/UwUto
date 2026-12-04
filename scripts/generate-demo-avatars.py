from pathlib import Path
import json
base=Path(__file__).resolve().parents[1]/'demo/avatars'
base.mkdir(parents=True,exist_ok=True)
people=[
 ('anya','Аня Соколова','#EDE5FF','#F0C3A8','#5B352B','#9B83D1','long',False),
 ('maks','Максим Волков','#DDEFFA','#E5B795','#263848','#3A87A6','short',True),
 ('dasha','Даша Миронова','#FFE6D7','#F1C8B0','#AD5F39','#E79570','bob',False),
 ('ilya','Илья Ковалёв','#DBF1E7','#D3A27F','#3C312E','#4D8A71','curl',False),
 ('sonya','Софья Лебедева','#F8E3ED','#EFC1A5','#523A40','#C37794','bun',True),
 ('nikita','Никита Орлов','#E4E9FF','#DDB294','#333748','#7486C7','short',False),
 ('alina','Алина Ким','#E2F3EA','#E8BF9D','#242B35','#55A18A','long',False),
 ('kirill','Кирилл Морозов','#FFEDD4','#D9A786','#76523D','#C58C4F','curl',True),
 ('lena','Елена Новикова','#E7EDF9','#F2CDB6','#724F3C','#6E86AC','bob',True)]
manifest=[]
for alias,name,bg,skin,hair,shirt,style,glasses in people:
 back={'long':f'<path d="M65 190V108c0-91 127-91 127 0v82l-39-5-51 8z" fill="{hair}"/>',
 'bob':f'<path d="M67 171V110c0-85 122-85 122 0v61l-31 16-57-4z" fill="{hair}"/>',
 'bun':f'<circle cx="158" cy="47" r="30" fill="{hair}"/><ellipse cx="128" cy="103" rx="60" ry="70" fill="{hair}"/>',
 'short':f'<ellipse cx="128" cy="105" rx="58" ry="62" fill="{hair}"/>',
 'curl':''.join(f'<circle cx="{x}" cy="{y}" r="{r}" fill="{hair}"/>' for x,y,r in [(79,100,21),(88,77,22),(108,59,23),(136,57,25),(163,73,23),(180,96,20)])}[style]
 front={'long':f'<path d="M76 116c-3-47 20-70 55-70 37 0 57 29 51 68-22-3-42-17-55-39-9 22-27 36-51 41z" fill="{hair}"/>',
 'bob':f'<path d="M77 114c-8-50 17-70 51-70s62 26 52 69c-12-19-24-30-36-35l-1 24-37-15-29 27z" fill="{hair}"/>',
 'bun':f'<path d="M78 112c-8-49 14-69 49-69s59 24 52 68c-20-10-33-23-44-44-13 22-31 37-57 45z" fill="{hair}"/>',
 'short':f'<path d="M76 116c-9-28-5-57 21-70 29-17 63-2 86 13-7 11-18 20-38 23l-31 3-27 27-11 4z" fill="{hair}"/>',
 'curl':''.join(f'<circle cx="{x}" cy="{y}" r="{r}" fill="{hair}"/>' for x,y,r in [(85,95,17),(101,77,18),(123,70,19),(145,76,19),(164,91,18)])}[style]
 frames='<g fill="none" stroke="#344357" stroke-width="4"><rect x="90" y="116" width="34" height="25" rx="10"/><rect x="133" y="116" width="34" height="25" rx="10"/><path d="M124 124h9m-43-1-11-3m88 3 10-3"/></g>' if glasses else ''
 svg=f'''<svg xmlns="http://www.w3.org/2000/svg" width="512" height="512" viewBox="0 0 256 256" role="img" aria-label="Вымышленный персонаж: {name}">
<rect width="256" height="256" rx="48" fill="{bg}"/>
<circle cx="206" cy="48" r="17" fill="white" opacity=".55"/>
<circle cx="43" cy="176" r="9" fill="white" opacity=".55"/>
{back}
<path d="M40 256v-24c0-35 33-49 63-49h50c30 0 63 14 63 49v24" fill="{shirt}"/>
<path d="M106 173h44v30c0 20-44 20-44 0z" fill="{skin}"/>
<path d="M106 179c9 12 33 12 44 0v10c-12 12-32 12-44 0z" fill="#A66F58" opacity=".18"/>
<circle cx="78" cy="126" r="12" fill="{skin}"/><circle cx="178" cy="126" r="12" fill="{skin}"/>
<ellipse cx="128" cy="124" rx="49" ry="62" fill="{skin}"/>
{front}
<g fill="none" stroke="{hair}" stroke-width="4" stroke-linecap="round"><path d="M97 111q10-6 20-1"/><path d="M140 110q9-5 18 2"/></g>
<g fill="#2D333E"><circle cx="108" cy="126" r="3.5"/><circle cx="148" cy="126" r="3.5"/></g>
<g fill="#D97F83" opacity=".24"><ellipse cx="94" cy="142" rx="10" ry="6"/><ellipse cx="162" cy="142" rx="10" ry="6"/></g>
<path d="M129 128l-4 13h8" fill="none" stroke="#AA735E" stroke-width="3" stroke-linecap="round" opacity=".6"/>
<path d="M117 154q11 10 23 0" fill="none" stroke="#925E56" stroke-width="3.5" stroke-linecap="round"/>
{frames}
<path d="M93 190q35 42 70 0" fill="none" stroke="white" stroke-width="6" opacity=".8"/>
<path d="M62 248v-18m132 18v-18" fill="none" stroke="white" stroke-width="4" opacity=".25" stroke-linecap="round"/>
</svg>'''
 (base/(alias+'.svg')).write_text(svg)
 manifest.append({'alias':alias,'name':name,'email':alias+'@demo.uwuto.local','file':alias+'.png'})
(base/'manifest.json').write_text(json.dumps(manifest,ensure_ascii=False,indent=2)+'\n')
