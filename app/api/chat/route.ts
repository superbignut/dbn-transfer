import { streamText } from 'ai';
import { createOpenAI } from '@ai-sdk/openai';


const openai = createOpenAI({
  apiKey: "sk-12c4ab85a30947a2998968689975d613",
  baseURL: "https://api.deepseek.com",
  compatibility:"strict"
})


export async function POST(req: Request) {

  // console.log(req)

  
  const data = await req.json();

  console.log(data)

  const messages = data.messages



  return 

  const result = streamText({
    model: openai("deepseek-chat"),
    system: 'You are a helpful assistant.',
    messages,
  });


  console.log("this is ------------------> ",result)

  return result.toDataStreamResponse();
}