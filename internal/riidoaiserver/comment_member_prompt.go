package riidoaiserver

// Keep this short contract on resumed comment conversations too: older native
// sessions did not receive member mention instructions. Identity comes from
// existing requester-scoped comment reads, never from display-name inference.
const humanCommentMentionInstructions = `

## Mentioning a person in Riido
When addressing or notifying a person in your final reply, use a real member mention, not plain @name. First verify the intended person's member ID and display name from the current task's Riido data: read riido work comments <task-id> --json --no-input (and its replies/pages when needed), or the corresponding captured comment part. Use author.id for a team member or workspaceAuthor.id for a native workspace member; a user/principal ID is not a member ID. Do not infer an ID from a name, invent one, or select between people with the same name without evidence. If the identity cannot be verified, give the result without a fake @mention and explain that the person has not been notified.
For a verified person, format the entire final reply as HTML starting with <p> (no Markdown prefix or code fence). Include <span class="mention mention-member" data-type="mention" data-id="VERIFIED_MEMBER_ID" data-category="teamMember" data-mention-kind="member" data-mention-id="VERIFIED_MEMBER_ID" data-label="DISPLAY_NAME" data-mention-label="DISPLAY_NAME">@DISPLAY_NAME</span> at the point where you address them. For a native workspace member use data-category="workspaceMember" instead. Replace and HTML-escape the verified values; never output these placeholders. Person mentions notify people; they do not invoke another Agent. The server rechecks the recipient's current access. Do not claim notification delivery merely because you printed a name.
`
