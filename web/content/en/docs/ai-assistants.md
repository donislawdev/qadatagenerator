---
title: Let an AI assistant make the data
seoTitle: "MCP server for test data: Claude, Copilot, Codex"
description: "qadg mcp lets Claude, Copilot, Codex and other AI assistants plan test data, make it and check results, only in the folders you open. Off until you allow it."
lead: "You say what your test needs, and the assistant plans the data, makes the files and reads the right answers from the manifest. It works only in the folders you open, and it can do nothing until you allow it."
---

## Set it up

You need an assistant app that runs on your computer and can start MCP servers. MCP is the way such apps use other programs. `qadg` is the server, so there is nothing else to install.

**1. Allow it.** Open a folder you keep for test data, one that is already there:

```bash
qadg mcp allow act --folder ./test-data
```

With `allow read` in place of `allow act`, assistants can plan data and read files in the folder, and make none.

**2. Add it to your app.** This prints the text for the app and says where it goes:

```bash
qadg mcp config claude-code
```

The names it takes are `claude-desktop`, `claude-code`, `vs-code`, `codex`, `gemini-cli`, `grok-build`, `kimi-code` and `qwen-code`. For any other app, `qadg mcp config other` prints the command and its argument to fill in.

**3. Ask for something.** Say it in your own words:

- Make 50 customers with a PESEL and an email, damage a tenth of the rows, and save them as CSV in my test data folder.
- Read the manifest and write a test that checks every row my import should refuse.
- Make a recipe from openapi.yaml, and requests for Postman that go to http://localhost:3000.
- Which of these IBANs are wrong, and why?

The window does the first two steps too, on its Settings screen.

## What it may do

| You allowed | An assistant can |
|---|---|
| nothing | only be told how you allow it |
| `read` | list what `qadg` can make, check values, plan a dataset or damage and show you the first rows, and read recipes, CSV files, manifests and API descriptions in the open folders |
| `act` | do all of that, and write the files of a plan and recipes into the open folders |

It never writes over a file and never deletes one. It cannot leave the open folders, not through a link inside one either, and it cannot change what you allowed. If the file it planned to damage has changed since, it has to plan again.

It is asked to show you the plan before it makes files. Most apps also ask you before each of its steps, and that question is worth reading.

## What leaves your computer

`qadg` opens no network connection. The assistant app is another matter: what the assistant reads goes to the company that runs it, and that includes the rows of a file you ask it about.

So open a folder that holds test data and nothing else. A folder with real customers in it is not one to open. `qadg` refuses a whole disk, your whole home folder and folders on another computer.

A file from somebody else can also hold text written to mislead an assistant. The open folders are the limit of what such a text could reach through `qadg`.

## Take it back

```bash
qadg mcp status
qadg mcp deny act
qadg mcp deny --folder ./test-data
qadg mcp deny
```

`status` says what is allowed now. The next two take back making files and close one folder, and the last one takes back everything. Each works from the next thing the assistant asks for, and stops what it is making at that moment. Nothing has to be restarted.

## When something takes too long

One step of an assistant may take 45 seconds, because the apps stop waiting soon after. A larger dataset is stopped, nothing of it is left, and the assistant gives you the command that makes it in a terminal, where there is no limit.
