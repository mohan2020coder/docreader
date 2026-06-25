# User Guide

## Getting Started

### Accessing the Application

Open your browser and navigate to: **http://localhost:3000**

You will see the login page. If you don't have an account yet, click "Create account" to register.

### Registration

1. Click "Create account" on the login page
2. Fill in:
   - **Email address** (your login)
   - **Password** (minimum 8 characters)
   - **First name** and **Last name**
   - **Organization name** (e.g., "Acme Corp")
   - **Organization slug** (URL-friendly version, e.g., "acme-corp")
3. Click "Create account"
4. You are automatically logged in and redirected to the Dashboard

> **Note**: The first user in an organization is automatically assigned the `admin` role.

### Login

1. Enter your email and password
2. Click "Sign in"
3. You are redirected to the Dashboard

---

## Dashboard

The Dashboard provides an overview of your workspace:

- **Statistics Cards**: Total documents, knowledge bases, conversations, storage usage
- **Recent Uploads**: The 5 most recently uploaded documents
- **Storage Bar**: Shows used vs. available storage for your organization
- **Quick Actions**: Buttons to upload documents, create knowledge bases, or start a chat

---

## Documents

### Uploading a Document

1. Navigate to **Documents** in the sidebar
2. Click the **Upload** button
3. In the upload dialog:
   - Drag and drop a file, or click to browse
   - Select a project (or use the default)
   - Optionally assign to a knowledge base
   - Click "Upload"
4. The document appears in the list with status **Pending**

**Supported file types**:

| Type | Extensions | Max Size |
|------|-----------|----------|
| PDF | `.pdf` | 50 MB |
| Word | `.docx`, `.doc` | 50 MB |
| Text | `.txt`, `.md`, `.rst` | 50 MB |
| CSV | `.csv` | 50 MB |
| Excel | `.xlsx`, `.xls` | 50 MB |
| Images | `.png`, `.jpg`, `.jpeg`, `.gif`, `.tiff`, `.bmp` | 50 MB |

### Document Status

After upload, documents go through these statuses:

| Status | Description |
|--------|-------------|
| **Pending** | Waiting for processing |
| **Processing** | Being parsed and indexed |
| **Indexed** | Successfully processed and ready for search |
| **Failed** | Processing error (click to see error details) |

Processing happens automatically in the background. Once indexing is complete, the document's content is searchable via chat.

### Viewing Documents

The Documents page shows all your documents in a table or grid view. You can:

- **Filter** by status, project, or knowledge base
- **Search** by filename
- **Sort** by date, size, or name
- **Switch** between table and grid views

### Document Detail

Click on any document to see its details:

- **Metadata**: File name, type, size, page count, chunk count, status
- **Version history**: Track changes and previous versions
- **Actions**:
  - **Download**: Get the original file (presigned URL, 15-minute expiry)
  - **Reprocess**: Re-run the indexing pipeline (useful after KB rebuild)
  - **Delete**: Remove the document (soft delete)

---

## Knowledge Bases

A Knowledge Base (KB) is a collection of documents that the AI searches when answering questions. Think of it as a custom dataset for your AI assistant.

### Creating a Knowledge Base

1. Navigate to **Knowledge Bases** in the sidebar
2. Click the **Create Knowledge Base** button
3. Enter a **Name** and optional **Description**
4. Select a **Project**
5. Click "Create"

### Assigning Documents

1. Click on a knowledge base to open its detail page
2. Click **Assign Documents**
3. Search and select documents from the list
4. Click "Assign"

### Removing Documents

On the KB detail page, click the **X** button next to a document's name to remove it from the KB.

### Rebuilding Embeddings

If you need to re-process all documents in a KB (e.g., after changing the chunking strategy):

1. On the KB detail page, click **Rebuild Embeddings**
2. The status changes to **Indexing** with a progress bar
3. Wait for the process to complete — all documents are re-parsed, re-chunked, and re-embedded

### Indexing Status

The KB detail page shows:
- **Document count**: Number of assigned documents
- **Vector count**: Number of chunks indexed in Qdrant
- **Status**: Active, Indexing, or Error
- **Progress bar**: During rebuild operations

---

## Chat

Chat is where you ask natural-language questions about your documents.

### Starting a Chat

1. Navigate to **Chat** in the sidebar
2. Click **New Conversation**
3. Select a **Knowledge Base** (the AI will search this KB for answers)
4. Click "Start Chat"

### Asking Questions

1. Type your question in the message input
2. Press Enter or click Send
3. The AI searches your documents and streams the answer in real-time
4. Citations appear as badges below the answer — click to see details

**Example questions**:
- "What is the main topic of document X?"
- "Summarize the key findings from the Q4 report"
- "What does the contract say about termination clauses?"

### Streaming Responses

Answers appear token-by-token as the AI generates them. During long responses:
- Citations appear early (before the answer starts)
- You can stop generation by clicking the stop button
- The full message is saved once complete

### Citations

Each answer includes citations showing which documents and pages were used:

```
[Source: Q4_Report.pdf, Page 3] (score: 0.92)
```

Click on a citation to see the excerpt. Citations are deduplicated — the same source won't appear twice.

### Follow-up Questions

After each answer, the AI suggests 3-5 follow-up questions. Click any suggestion to ask it directly.

### Conversation History

- Your conversations are listed on the left sidebar
- Click any conversation to resume it
- Use the search bar to find conversations by title
- Click the trash icon to delete a conversation

### Switching Knowledge Bases

During a conversation, you can switch the knowledge base using the dropdown at the top. The KB change is saved and future messages will search the new KB.

---

## Settings

### Updating Your Profile

1. Navigate to **Settings** in the sidebar
2. Edit your **First Name** and **Last Name**
3. Click **Save Changes**
4. Your name updates everywhere in the application

### Account Information

The settings page also shows:
- **Email** (cannot be changed)
- **Role** (admin, member, or viewer)
- **Member since** date

---

## Admin Panel

The Admin panel is available for users with the `admin` role.

### Dashboard (Overview)

Shows system-wide statistics:
- Total documents, knowledge bases, users, organizations
- Total storage used across all organizations
- Total queries
- Documents breakdown by status (chart)
- Queries over time (bar chart, last 30 days)

### User Management

1. Navigate to **Admin > Users**
2. View all users across your organization
3. See: Name, email, role, status, join date
4. Delete users (soft delete)

### Organization Management

1. Navigate to **Admin > Organizations**
2. View all organizations (super admin)
3. See: Name, slug, storage used, storage limit, status, created date
4. Deactivate organizations (set `is_active: false`)

---

## Tips & Best Practices

### Document Quality
- **Clear text**: PDFs with selectable text work best. Scanned PDFs without OCR will fail
- **Formatting**: Well-structured documents with headings produce better chunks
- **File size**: Keep files under 50 MB (hard limit)
- **Images**: OCR supports English text in common image formats

### Knowledge Base Organization
- Group related documents into the same KB
- Keep KBs focused on a specific topic for better results
- A document can belong to only one KB at a time

### Asking Questions
- Be specific and clear
- Refer to document names if you know them
- Ask follow-up questions to drill deeper
- The AI can only answer based on indexed document content

### Performance
- First question after startup is **slow** (~30-40s) — Ollama loads the model into memory on first use
- Subsequent questions are much faster
- Rebuilding embeddings can take time for large KBs
- Processing happens in the background — you can continue using the app
