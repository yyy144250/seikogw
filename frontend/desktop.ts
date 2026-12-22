export type BackupView = {
  Summary: string;
  Path: string;
  Revision: string;
  Paid: number;
};
export type UpdateResult = {
  Latest: string;
  Available: boolean;
  Format: string;
};
export type BuddyState = {
  Warning: string;
  IDs: string[] | null;
  Revision: string;
  Port: number;
  Path: string;
};
import type { Snapshot } from "./LocalUsage";
import type { Call } from "./history";
import type { Rule } from "./routes";
type Provider = {
  ID: number;
  Name: string;
  URL: string;
  Enabled: boolean;
  Keys: { ID: number; Name: string; Source: string; Enabled: boolean }[];
};
export type PlanAccount = {
  Health: string;
  AccountRef: string;
  ID: string;
  Email: string;
};
export type PlanModel = { Slug: string; display_name: string };
export type PublishedModel = {
  ID: string;
  Name: string;
  Upstream: string;
  Kind: string;
  Context: number;
  Chat: boolean;
  Responses: boolean;
  Messages: boolean;
  Hidden: boolean;
  Source: { Label: string; Plan: string; Key: number; Provider: number };
};
export type State = {
  Protocols: string[];
  Launchers: import("./clientCapabilities").LauncherSpec[];
  Strategy: string;
  PlanID: string;
  Task: {
    ID: string;
    Name: string;
    Used: number;
    Spent: number;
    Limit: number;
    USD: number;
    Uncertain: boolean;
  };
  Clients: Record<
    string,
    {
      Provider: number;
      Account: number;
      Paused: boolean;
      Command: string;
      Model: string;
    }
  >;
  Routes: Rule[];
  Providers: Provider[];
  ChatOnly: boolean;
  Running: boolean;
  Active: number;
  Address: string;
  Account: number;
  Route: number;
  Model: string;
  Usage: Record<string, number>;
};
type Action = Promise<void>;
declare global {
  interface Window {
    runtime: { ClipboardSetText(text: string): Promise<void> };
    go: {
      main: {
        Desktop: {
          BackupCatalog(): Promise<BackupView>;
          CatalogBackups(): Promise<string[]>;
          RestoreCatalog(stamp: string, revision: string): Promise<BackupView>;
          InspectCatalog(): Promise<string>;
          AppVersion(): Promise<string>;
          CheckUpdate(): Promise<UpdateResult>;
          OpenRelease(tag: string, format: string): Action;
          State(): Promise<State>;
          RestartBuddy(client: string, revision: string): Action;
          RestartWorkBuddy(revision: string): Action;
          CodeBuddyCommand(id: string, revision: string): Promise<string>;
          BuddyStatus(client: string): Promise<BuddyState>;
          SetBuddy(
            client: string,
            ids: string[],
            port: number,
            revision: string,
          ): Action;
          WorkBuddyState(): Promise<BuddyState>;
          SetWorkBuddy(ids: string[], port: number, revision: string): Action;
          SyncSource(provider: number, key: number, id: string): Action;
          Directory(): Promise<PublishedModel[]>;
          SetVisible(id: string, on: boolean): Action;
          StartUnified(port: number): Action;
          Groups(): Promise<import("./UnifiedGroups").Group[]>;
          ChangeGroup(
            g: import("./UnifiedGroups").Group,
            remove: boolean,
          ): Action;
          PlanAccounts(): Promise<PlanAccount[]>;
          PlanQuota(
            id: string,
            refresh: boolean,
          ): Promise<import("./PlanQuota").Sample[]>;
          AuthorizePlan(previous: string): Action;
          RevokePlan(id: string): Action;
          PlanModels(id: string): Promise<PlanModel[]>;
          StartPlan(id: string, model: string, port: number): Action;
          Task(name: string, limit: number, usd: number): Action;
          CodexAccount(): Promise<import("./subscription").Subscription>;
          CodexSnapshot(): Promise<Snapshot | null>;
          CodeBuddyQuota(
            key: string,
          ): Promise<import("./CodeBuddyQuota").Quota>;
          Probe(id: number, model: string, kind: string): Promise<string>;
          History(): Promise<Call[]>;
          Project(id: string, unlink: boolean): Action;
          Login(setting: number): Promise<number>;
          ConnectProfile(model: string, window: number): Promise<string>;
          ConnectAccount(
            client: string,
            model: string,
            provider: number,
            key: number,
          ): Promise<string>;
          Connect(client: string, model: string): Promise<string>;
          OpenNativeCodex(model: string): Promise<boolean>;
          OpenClient(client: string): Action;
          RestartCodex(revision: string): Action;
          Disconnect(client: string): Action;
          SaveRoute(rule: Rule): Action;
          DeleteRoute(id: number): Action;
          Edit(id: number, name: string, url: string): Action;
          Remove(id: number, key: number): Action;
          Add(name: string, url: string): Action;
          Rename(id: number, name: string): Action;
          Toggle(id: number, key: number, on: boolean): Action;
          SaveLocalKey(
            id: number,
            key: number,
            name: string,
            value: string,
          ): Action;
          AddKey(id: number, name: string, value: string, env: boolean): Action;
          Models(id: number): Promise<string[] | null>;
          Reload(): Action;
          CodexPreview(): Promise<{
            IDs?: string[];
            OriginalModel: string;
            OriginalProvider: string;
            Path: string;
            Model: string;
            Address: string;
            Connected: boolean;
            Conflict: boolean;
            Current: boolean;
            Last: {
              Provider: number;
              Requested: string;
              Upstream: string;
              Status: number;
              At: number;
            } | null;
            Revision: string;
          }>;
          RebindCodex(
            model: string,
            revision: string,
            route: number,
            account: number,
          ): Action;
          SetCodexList(ids: string[], revision: string): Action;
          SetCodexApp(model: string, revision: string): Action;
          AccountModels(id: number, key: number): Promise<string[]>;
          StartAccount(id: number, key: number, port: number): Action;
          StartRoutes(port: number, strategy: string): Action;
          StartChat(id: number, model: string, port: number): Action;
          Start(id: number, model: string, port: number): Action;
          Stop(): Action;
          AccessKey(): Promise<string>;
        };
      };
    };
  }
}
export const api = () => window.go.main.Desktop;
