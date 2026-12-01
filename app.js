'use strict';
const $=id=>document.getElementById(id);
const el=(tag,text='',cls='')=>Object.assign(document.createElement(tag),{textContent:text,className:cls});
const uid=()=>crypto.randomUUID();
const normal=s=>s.normalize('NFD').replace(/[\u0300-\u036f]/g,'').toLocaleLowerCase('pt-BR');
const initials=s=>s.split(/\s+/).filter((_,i,a)=>i===0||i===a.length-1).map(v=>v[0]).join('').toUpperCase();
let state,department,editing=false,activate=false,zoom=1,offset={x:0,y:0},drag=null,timer;
let day='';
function today(){const parts=new Intl.DateTimeFormat('sv-SE',{timeZone:'America/Sao_Paulo',year:'numeric',month:'2-digit',day:'2-digit'});return parts.format(new Date())}
function away(p){return !!(p.Start&&p.Start<=day&&day<=p.End)}
const canEdit=d=>state.access==='geral'||(state.access==='admin'&&state.dept===d.ID);
const current=()=>state.departments.find(d=>d.ID===department);
const role=(d,p)=>d.Roles.find(r=>r.ID===p.Role);
function available(d,s){
 const ids=new Set();
 for(const owner of s.Owners||[]){const p=d.People.find(x=>x.ID===owner);if(!p)continue;
 if(!away(p))ids.add(owner);else for(const id of s.Covers?.[owner]||[]){const r=d.People.find(x=>x.ID===id);if(r&&!away(r))ids.add(id)}}
 return ids;
}
function notify(msg){clearTimeout(timer);$('message').textContent=msg;$('message').hidden=false;timer=setTimeout(()=>$('message').hidden=true,5000)}
async function request(path,data){
 const res=await fetch('/api/'+path,data===undefined?{}:{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(data)});
 const value=await res.json();if(!res.ok){if(res.status===401&&state){location.reload()}throw Error(value.error||'Falha de comunicação.')}return value
}
function button(text,fn,cls=''){const b=el('button',text,cls);b.type='button';b.onclick=fn;return b}
function option(select,value,name){select.add(new Option(name,value))}
function select(values,id){const s=el('select');values.forEach(([v,n])=>option(s,v,n));if(id!==undefined)s.value=id;return s}
function field(parent,label,control){const l=el('label',label);l.append(control);parent.append(l);return control}
function input(type,value='',required=true){const n=el('input');n.type=type;n.value=value;n.required=required;return n}
function check(parent,name,checked){const c=input('checkbox','',false);c.checked=checked;const l=el('label','','check');l.append(c,document.createTextNode(name));parent.append(l);return c}
function modal(name){$('dialogTitle').textContent=name;$('content').replaceChildren();if(!$('dialog').open)$('dialog').showModal();return $('content')}
function form(name,onSave){const c=modal(name),f=el('form'),err=el('p','','error'),ok=el('button','Salvar','primary');c.append(f,err);ok.type='submit';f.onsubmit=async e=>{e.preventDefault();ok.disabled=true;try{await onSave();}catch(e){err.textContent=e.message}finally{ok.disabled=false}};return [f,ok]}
function setMode(on){activate=on;$('activation').hidden=!on;$('authTitle').textContent=on?'Ativar conta':'Entrar na equipe';$('toggleAuth').textContent=on?'Já tenho uma conta':'Ativar conta com convite';$('submitAuth').textContent=on?'Ativar e entrar':'Entrar';$('accepted').required=on;$('code').required=on;$('password').minLength=on?10:1;$('password').autocomplete=on?'new-password':'current-password'}
$('toggleAuth').onclick=()=>setMode(!activate);
$('auth').onsubmit=async e=>{e.preventDefault();$('submitAuth').disabled=true;try{await request(activate?'activate':'login',{Email:$('email').value,Password:$('password').value,Code:$('code').value,Accepted:$('accepted').checked});$('password').value='';$('code').value='';await refresh(true)}catch(e){$('authError').textContent=e.message}finally{$('submitAuth').disabled=false}};
$('logout').onclick=async()=>{await request('logout',{});location.reload()};
$('close').onclick=()=>$('dialog').close();
async function refresh(initial=false){
 const next=await request('state');state=next;day=today();if(!department)department=state.dept||state.departments[0].ID;
 $('identity').textContent=state.email;$('logout').hidden=false;$('login').hidden=true;$('workspace').hidden=false;
 $('globalActions').hidden=state.access!=='geral';$('dept').replaceChildren();state.departments.forEach(d=>option($('dept'),d.ID,d.Name));$('dept').value=department;
 if(initial)fit();render()
}
function switchDept(id){department=id;$('dept').value=id;editing=false;fit();render()}
$('dept').onchange=()=>switchDept($('dept').value);
$('edit').onclick=()=>{editing=!editing;render()};
$('query').oninput=renderList;
function transform(){const w=$('world');w.style.transform='translate('+offset.x+'px,'+offset.y+'px) scale('+zoom+')';$('scale').textContent=Math.round(zoom*100)+'%'}
function fit(){
 const d=current(),boxes=[...d.Areas.map(a=>[a.X,a.Y,a.X+a.W,a.Y+a.H]),...d.People.map(p=>[p.X-65,p.Y-50,p.X+65,p.Y+55])];
 if(!boxes.length)boxes.push([-200,-120,200,120]);
 const bounds=[Infinity,Infinity,-Infinity,-Infinity];for(const b of boxes){for(let i=0;i<4;i++)bounds[i]=i<2?Math.min(bounds[i],b[i]):Math.max(bounds[i],b[i])}
 const [x,y,r,b]=bounds;zoom=Math.min(1.4,($('canvas').clientWidth-45)/(r-x),($('canvas').clientHeight-60)/(b-y));offset={x:-(r+x)*zoom/2,y:-(b+y)*zoom/2};transform()
}
function changeZoom(n,x=0,y=0){const z=Math.max(.000001,Math.min(4,zoom*n));offset={x:x-(x-offset.x)*z/zoom,y:y-(y-offset.y)*z/zoom};zoom=z;transform()}
$('fit').onclick=fit;$('plus').onclick=()=>changeZoom(1.25);$('minus').onclick=()=>changeZoom(.8);
$('canvas').onwheel=e=>{e.preventDefault();const b=$('canvas').getBoundingClientRect();changeZoom(e.deltaY>0?.85:1.18,e.clientX-b.left-b.width/2,e.clientY-b.top-b.height/2)};
const coords=(n,o)=>{n.style.left=o.X+'px';n.style.top=o.Y+'px'};
function badge(d,p){const b=el('span',initials(p.Name),'badge');b.style.setProperty('--color',role(d,p).Color);return b}
function render(){
 const d=current();$('world').replaceChildren();$('edit').hidden=!canEdit(d);$('edit').textContent=editing?'Concluir edição':'Editar mapa';$('tools').hidden=!editing;
 for(const a of d.Areas){const n=button(a.Name,()=>editing&&areaEditor(a.ID),'area');n.dataset.area=a.ID;coords(n,a);n.style.width=a.W+'px';n.style.height=a.H+'px';$('world').append(n)}
 for(const p of d.People){const n=button('',()=>profile(d,p),'desk'+(away(p)?' away':''));n.title=p.Name;n.dataset.person=p.ID;n.append(badge(d,p),el('strong',p.Name+(away(p)?' · Férias':'')));coords(n,p);$('world').append(n)}
 $('legend').textContent=editing?'Arraste para mover · Clique para editar':'Arraste a planta · Role para ampliar';transform();renderList();
 const warnings=[];
 for(const dep of state.departments.filter(canEdit))for(const s of dep.Services){
  const owners=s.Owners||[];
  if(!available(dep,s).size){warnings.push(dep.Name+' · '+s.Name+' sem cobertura');continue}
  for(const p of dep.People.filter(p=>owners.includes(p.ID)&&away(p))){
   if(!(s.Covers?.[p.ID]||[]).some(id=>dep.People.some(r=>r.ID===id&&!away(r))))warnings.push(s.Name+' · definir substituição de '+p.Name)
  }
 }
 $('alerts').hidden=!warnings.length;$('alerts').textContent='Pendências do departamento: '+warnings.join(' / ')
}
function renderList(){
 const list=$('list');list.replaceChildren();const term=normal($('query').value.trim());let count=0;
 for(const d of state.departments){if(!term&&d.ID!==department)continue;
 for(const p of d.People){const own=d.Services.filter(s=>s.Owners?.includes(p.ID));const active=d.Services.filter(s=>available(d,s).has(p.ID));
 const matched=active.filter(s=>normal(s.Name).includes(term));
 if(term&&!normal(p.Name+' '+role(d,p).Name).includes(term)&&!matched.length)continue;
 count++;const row=button('',()=>{if(d.ID!==department)switchDept(d.ID);offset={x:-p.X*zoom,y:-p.Y*zoom};transform();profile(d,p)},'row');
 const info=el('span',p.Name+(away(p)?' · Férias':''));info.append(el('small',role(d,p).Name+' · '+d.Name));const names=(term&&matched.length?matched:own).map(s=>s.Name);if(names.length)info.append(el('small',names.join(' · ')));row.append(badge(d,p),info);list.append(row)}}
 if(!count)list.append(el('p',term?'Nenhum responsável disponível para essa busca.':'Nenhuma pessoa neste setor.','empty'))
}
function profile(d,p){
 const c=modal(p.Name);c.append(el('p',role(d,p).Name+' · '+d.Name));if(away(p))c.append(el('p','Em férias até '+p.End,'detail'));
 for(const s of d.Services){const own=s.Owners?.includes(p.ID);if(!own&&!available(d,s).has(p.ID))continue;
 const box=el('div','','detail');box.append(el('h3',s.Name));
 if(own&&away(p)){const subs=(s.Covers?.[p.ID]||[]).map(id=>d.People.find(v=>v.ID===id)).filter(v=>v&&!away(v));box.append(el('p',subs.length?'Substituição: '+subs.map(v=>v.Name).join(', '):'Sem substituto designado'))}else if(!own)box.append(el('p','Cobertura temporária'));c.append(box)}
 if(canEdit(d))c.append(button('Editar pessoa e férias',()=>personEditor(p.ID)))
}
async function save(d){
 try{await request('save',{Data:d})}catch(e){if(e.message.includes('atualizado'))await refresh();throw e}
 $('dialog').close();await refresh()
}
const draft=()=>structuredClone(current());
function center(){return {X:Math.round(-offset.x/zoom),Y:Math.round(-offset.y/zoom)}}
function personEditor(id){
 const d=draft(),p=d.People.find(x=>x.ID===id)||{ID:uid(),Name:'',Role:d.Roles[0].ID,Start:'',End:'',...center()};
 const [f,ok]=form(id?'Editar pessoa':'Nova pessoa',async()=>{
 if((start.value||end.value)&&(!start.value||!end.value||start.value>end.value))throw Error('Informe o início e o fim das férias em ordem.');
 if(p.Start!==start.value||p.End!==end.value)for(const s of d.Services){if(s.Covers)delete s.Covers[p.ID]}
 Object.assign(p,{Name:name.value.trim(),Role:r.value,Start:start.value,End:end.value});if(!id)d.People.push(p);await save(d)});
 const name=field(f,'Nome',input('text',p.Name)),r=field(f,'Cargo',select(d.Roles.map(r=>[r.ID,r.Name]),p.Role)),start=field(f,'Início das férias',input('date',p.Start,false)),end=field(f,'Fim das férias',input('date',p.End,false));
 f.append(el('p','Ao alterar o período, revise as substituições em Abrangências.'),ok);
 if(id)f.append(button('Remover pessoa',async()=>{
  if(!confirm('Remover '+p.Name+' do mapa e das abrangências?'))return;
  d.People=d.People.filter(x=>x.ID!==id);
  for(const s of d.Services){s.Owners=(s.Owners||[]).filter(x=>x!==id);if(s.Covers){delete s.Covers[id];for(const owner in s.Covers)s.Covers[owner]=s.Covers[owner].filter(x=>x!==id)}}
  try{await save(d)}catch(e){notify(e.message)}
 }))
}
function areaEditor(id){const d=draft(),a=d.Areas.find(x=>x.ID===id)||{ID:uid(),Name:'',W:260,H:160,...center()};const [f,ok]=form(id?'Editar área':'Nova área',async()=>{Object.assign(a,{Name:n.value.trim(),W:w.valueAsNumber,H:h.valueAsNumber});if(!id)d.Areas.push(a);await save(d)});const n=field(f,'Nome da área',input('text',a.Name)),w=field(f,'Largura',input('number',a.W)),h=field(f,'Altura',input('number',a.H));w.min=h.min=50;f.append(ok);if(id)f.append(button('Remover área',async()=>{if(confirm('Remover a área? As mesas permanecem no mapa.')){d.Areas=d.Areas.filter(x=>x.ID!==id);try{await save(d)}catch(e){notify(e.message)}}}))}
function roleEditor(id){const d=draft(),r=d.Roles.find(v=>v.ID===id)||{ID:uid(),Name:'',Color:'#bdd8ae'};const [f,ok]=form('Cargo',async()=>{r.Name=n.value.trim();r.Color=c.value;if(!id)d.Roles.push(r);await save(d)});const n=field(f,'Nome do cargo',input('text',r.Name)),c=field(f,'Cor no mapa',input('color',r.Color));f.append(ok)}
function serviceEditor(id){
 const d=draft(),s=d.Services.find(v=>v.ID===id)||{ID:uid(),Name:'',Owners:[],Covers:{}};
 const choices=[];
 const [f,ok]=form('Abrangência',async()=>{s.Name=n.value.trim();s.Owners=[];s.Covers={};for(const entry of choices){if(entry.c.checked){s.Owners.push(entry.p.ID);s.Covers[entry.p.ID]=entry.reps.filter(v=>v.c.checked).map(v=>v.id)}}if(!id)d.Services.push(s);await save(d)});
 const n=field(f,'Serviço',input('text',s.Name));f.append(el('h3','Responsáveis'));
 for(const p of d.People){const c=check(f,p.Name,s.Owners?.includes(p.ID)),reps=[];if(p.Start&&p.End>=day){const box=el('fieldset');box.append(el('legend','Substitutos de '+p.Name+' · '+p.Start+' a '+p.End));box.hidden=!c.checked;c.onchange=()=>box.hidden=!c.checked;
 for(const other of d.People.filter(o=>o.ID!==p.ID))reps.push({id:other.ID,c:check(box,other.Name,s.Covers?.[p.ID]?.includes(other.ID))});f.append(box)}choices.push({p,c,reps})}
 f.append(ok)
}
function catalog(isRole){const d=current(),c=modal(isRole?'Cargos do setor':'Abrangências do setor'),edit=isRole?roleEditor:serviceEditor;
 for(const item of isRole?d.Roles:d.Services)c.append(button(item.Name,()=>edit(item.ID),'row'));c.append(button(isRole?'＋ Criar cargo':'＋ Criar abrangência',()=>edit(),'primary'))}
$('tools').onclick=e=>{const fn={person:personEditor,area:areaEditor,role:()=>catalog(true),service:()=>catalog(false)}[e.target.dataset.action];if(fn)fn()};
$('newDept').onclick=()=>{const [f,ok]=form('Novo departamento',async()=>{department=await request('department',{Name:n.value});editing=false;$('dialog').close();await refresh(true)});const n=field(f,'Nome do departamento',input('text'));f.append(ok)};
$('invite').onclick=()=>{const [f,ok]=form('Convidar pessoa',async()=>{const res=await request('invite',{Email:n.value,Access:r.value,Dept:d.value});const c=modal('Convite criado');c.append(el('p','Envie este código em particular ao e-mail informado. Ele vale por 24 horas e permite uma ativação.'));const code=input('text',res.code);code.readOnly=true;field(c,'Código de ativação',code);code.select()});const n=field(f,'E-mail @renapsi.com',input('email')),r=field(f,'Perfil',select([['leitor','Visualizador'],['admin','Administrador de departamento']])),d=field(f,'Departamento',select(state.departments.map(x=>[x.ID,x.Name]),department));f.append(ok)};
let suppressClick=false;
$('canvas').addEventListener('click',e=>{if(suppressClick){e.preventDefault();e.stopImmediatePropagation();suppressClick=false}},true);
$('canvas').onpointerdown=e=>{
 if(e.button!==0||e.target.closest('.zoom'))return;const node=e.target.closest('.desk,.area');const d=draft(),item=editing&&node&&(node.dataset.person?d.People.find(p=>p.ID===node.dataset.person):d.Areas.find(a=>a.ID===node.dataset.area));
 drag={x:e.clientX,y:e.clientY,ox:item?item.X:offset.x,oy:item?item.Y:offset.y,item,node,d,id:e.pointerId,moved:false}
};
$('canvas').onpointermove=e=>{if(!drag||drag.id!==e.pointerId)return;let dx=e.clientX-drag.x,dy=e.clientY-drag.y;if(!drag.moved&&Math.hypot(dx,dy)<5)return;drag.moved=true;$('canvas').setPointerCapture(e.pointerId);if(drag.item){drag.item.X=Math.round(drag.ox+dx/zoom);drag.item.Y=Math.round(drag.oy+dy/zoom);coords(drag.node,drag.item)}else{offset={x:drag.ox+dx,y:drag.oy+dy};transform()}};
window.addEventListener('pointerup',async()=>{if(!drag)return;const op=drag;drag=null;if(!op.moved)return;suppressClick=true;setTimeout(()=>suppressClick=false,0);if(op.item){try{await request('save',{Data:op.d})}catch(e){notify(e.message)}await refresh()}});
$('canvas').onpointercancel=()=>{drag=null;render()};
async function init(){const code=new URLSearchParams(location.hash.slice(1)).get('ativar');if(code){$('code').value=code;history.replaceState(null,'','/')}setMode(!!code);
 try{await refresh(true)}catch(e){$('login').hidden=false;if(e.message!=='Entre com sua conta.')$('authError').textContent=e.message}
 setInterval(()=>{if(state&&!editing&&!drag&&!$('dialog').open&&!document.hidden)refresh().catch(e=>notify(e.message))},15000)}
init();
