'use client';

import { FormEvent, useState } from 'react';
import { useChat } from 'ai/react';


export default function Chat() {
  const chat_id = "123"

  const { messages, append } = useChat({
    id:chat_id,
    api:"http://localhost:8080/api/chat1"
    // api:"/api/chat1"
  });
  const [input, setInput] = useState('');
  const handleSubmit = (e : FormEvent<HTMLFormElement>) => {
    e.preventDefault();
      append({
        id: chat_id,
        role: 'user',
        content: input,
      })
    setInput('');
  };
  console.log("this is a refresh")
  return (
    <div className='mx-auto flex h-screen max-w-3xl flex-col bg-gray-50'>
        <div className="flex-1 space-y-4 overflow-y-auto p-4">
            {messages.map((message, index) => (
                
                <div key={index} className="mb-4">

                  <strong>{`${message.role}: `}</strong>

                  <div> {`${message.content}`}</div>
                
                </div>
            ))}
        </div>

      <form onSubmit={handleSubmit} className='border-t border-red-200 bg-white p-4'>
        <input
          value={input}
          placeholder="Send a message..."
          onChange={e => setInput(e.target.value)}
          className='flex-1 rounded-lg border border-gray-300 px-4 py-2 focus:outline-none focus:ring-2 focus:ring-blue-500 disabled:cursor-not-allowed disabled:opacity-50 text-2xl'
        />
      </form>
    </div>
  );
}