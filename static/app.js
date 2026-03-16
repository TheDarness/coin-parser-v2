let currentTypeTimer=null

function typeWriter(text,element,isError=false){

if(currentTypeTimer)clearTimeout(currentTypeTimer)

element.innerHTML=''
element.className='result-display '+(isError?'error':'success')

const characters=Array.from(text)
let i=0

function type(){

if(i<characters.length){
element.innerHTML+=characters[i]
i++
currentTypeTimer=setTimeout(type,20)
}else{
currentTypeTimer=null
}

}

type()

}

async function handleRequest(type){

const btn=event.target
const display=document.getElementById('result')

btn.disabled=true
display.innerHTML='<div class="skeleton" style="width:100%"></div>'

try{

let url=''
let valid=true

if(type==='rate'){

const b=document.getElementById('base').value.trim()
const q=document.getElementById('quote').value.trim()
const a=document.getElementById('amount').value

if(!b||!q)valid=false

url=`/api/rate?base=${b}&quote=${q}&amount=${a}`

}else{

const s=document.getElementById('symbol').value.trim()
const f=document.getElementById('fiat').value.trim()

if(!s)valid=false

url=`/api/stats?symbol=${s}&fiat=${f}`

}

if(!valid){
typeWriter("Помилка: Заповни всі поля!",display,true)
return
}

const response=await fetch(url)

const contentType=response.headers.get("content-type")

if(!contentType||!contentType.includes("application/json")){
throw new Error("Сервер повернув не JSON")
}

const data=await response.json()

if(!response.ok||data.error){
throw new Error(data.error||`Статус ${response.status}`)
}

let message=""

if(type==='rate'){
message=`Результат: ${data.amount} ${data.base} = ${data.final_rate.toFixed(2)} ${data.quote}`
}else{
message=`Стата ${data.Rate.toFixed(2)}: Мін ${data.Min24h} | Макс ${data.Max24h}`
}

typeWriter(message,display)

}catch(err){

typeWriter("Помилка: "+err.message,display,true)

}finally{

btn.disabled=false

}

}