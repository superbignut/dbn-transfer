'use client'

import Chat from "./chat"

export type WorkspaceProps = {
    databaseId:string
    onMessage : string
    onReply : string
}


export default function Workspace({
  databaseId,
  onMessage,
  onReply,
}: WorkspaceProps) {
  return (
    <div className="">
      <Chat>
        
      </Chat>
    </div>
  );
}
