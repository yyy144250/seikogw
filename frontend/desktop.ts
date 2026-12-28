import type { TraceRun, TraceScope } from "./traceRun";
import type { TraceQuery, TraceReport } from "./traceReport";
export type AccountBundle = {
  Version: number;
  Providers: { Name: string; URL: string; Labels: string[] }[];
  ChatGPT: number;
};
export type BackupView = {
  Summary: string;
  Path: string;
  Revision: string;
  Paid: number;
};
export type UpdateResult = {
  Latest: string; // 可提示的最新版本号
  Available: boolean; // 是否比当前版本新
  Format: string; // 建议下载的安装包格式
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
  ID: number; // 供应商稳定 ID
  Name: string; // 显示名称
  URL: string; // 上游地址
  Enabled: boolean; // 供应商总开关
  Keys: {
    ID: number; // 密钥稳定 ID
    Name: string; // 用户备注名
    Source: string; // 来源：env、local 或 pending
    Enabled: boolean; // 是否参与选路
  }[]; // 密钥清单，不含原文
};
export type PlanAccount = {
  Health: string;
  AccountRef: string; // 脱敏账号引用
  ID: string; // 本地注册 ID
  Email: string; // 登录邮箱
};
export type PlanModel = {
  Slug: string; // 订阅侧模型 ID
  display_name: string; // 展示名
};
export type Price = { Input: number; Cache: number; Output: number };
export type PublishedModel = {
  Meta: {
    Release?: string;
    Display: string;
    Owner: string;
    Version: string;
    Capabilities: string[] | null;
    MaxOutput: number;
    Window: number;
    Updated: number;
    Price: Price | null;
    Local: boolean;
    ReferenceAt: number;
    ReferencePrice: boolean;
    ReferenceWindow: boolean;
  };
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
  Protocols: string[]; // 当前网关开放的协议
  Launchers: import("./clientCapabilities").LauncherSpec[]; // 可自动启动的客户端
  Strategy: string; // 当前选路策略
  PlanID: string; // 当前订阅账号。非订阅模式为空
  Runs: {
    Handoff: import("./Handoffs").Handoff | null;
    CardActive: boolean;
    CardApplied: boolean;
    ReviewState: string;
    ReviewResult: string;
    Process: import("./runBudget").ProcessView;
    Task: State["Task"];
    Client: string;
    Model: string;
    Command: string;
    Paused: boolean;
    Started: number;
    Usage: State["Usage"];
  }[];
  Task: {
    ID: string; // 任务 ID
    Name: string; // 任务名称
    Used: number; // 已受理请求数
    Spent: number; // 已结算费用
    Limit: number; // 次数上限。0 表示不限制
    USD: number; // 金额上限。0 表示不限制
    Uncertain: boolean; // 费用无法准确结算后停止按金额放行
  };
  Managed?: string[];
  CodexBackupPresent?: boolean;
  LatestProject?: { Project: string; Entry: State["Clients"][string] } | null;
  Clients: Record<
    string,
    {
      Revision?: string;
      Opened?: boolean;
      Latest?: (Pick<Call, "ID" | "Model" | "Outcome" | "StreamEnd" | "Generation" | "At">) | null;
      Provider: number; // 独立线路绑定的供应商
      Account: number; // 独立线路绑定的密钥
      Paused: boolean; // 账号失效后暂停
      Command: string; // 启动命令
      Model: string; // 锁定模型
    }
  >;
  Routes: Rule[]; // 别名路由
  Providers: Provider[]; // 供应商清单
  ChatOnly: boolean; // 是否强制 Chat
  Running: boolean; // 网关是否在运行
  Active: number; // 可用上游数量
  Address: string; // 监听地址
  Account: number; // 锁定的密钥 ID
  Route: number; // 当前模式：供应商 ID，或 -1/-2/-3
  Model: string; // 锁定的模型名
  Usage: Record<string, number>; // 本次启动以来的汇总数字
};
type TracePrice = { input:number;cached:number;output:number };
type Action = Promise<void>;
declare global {
  interface Window {
    runtime: {
      ClipboardSetText(text: string): Promise<void>;
      EventsOn?(event: string, callback: (action: string) => void): () => void;
    };
    go: {
      main: {
        Desktop: {
          TraceRegister(scope: TraceScope, rotate: boolean): Action;
          TraceSetPrice(scope: TraceScope, provider: string, model: string, price: TracePrice): Action;
          TracePrices(scope: TraceScope): Promise<(TracePrice & {provider:string;model:string})[]>;
          TraceApps(): Promise<TraceScope[]>;
          TraceReport(query: TraceQuery): Promise<TraceReport>;
          TraceRun(scope: TraceScope, id: string): Promise<TraceRun>;
          TraceListening(): Promise<boolean>;
          TraceListen(start: boolean): Action;
          OpenExtension(id:string,page:string): Action;
          ExtensionTicket(id:string,action:string,requestID:string): Promise<string>;
          Extensions(): Promise<import("./useExtensions").Extension[]>;
          PickExtension(): Promise<import("./useExtensions").Extension | null>;
          RegisterExtension(digest:string): Action;
          EnableExtension(id:string,digest:string,permissions:string[]): Action;
          ChangeExtension(id:string,action:string): Action;
          BenchChooseRepo(): Promise<string>;
          BenchPlan(config: string): Promise<string>;
          BenchHistory(full:boolean): Promise<string>;
          BenchCancel(id:string): Promise<void>;
          BenchExport(id:string): Promise<boolean>;
          BenchStart(id: string, cli: boolean): Promise<string>;
          BenchImport(data: string): Promise<string>;
          BenchExamples(): Promise<string>;
          BenchRecheck(id: string): Promise<string>;
          QualityReview(query:import("./QualityReview").QualityQuery):Promise<import("./QualityReview").QualityReport>;
          QualityDifference(before:string,after:string,snapshot:number):Promise<import("./EnvironmentDiff").Check["Difference"]>;
          ProviderHealth(days:number):Promise<import("./health").HealthReport>;
          CompareUsage(before:string,after:string,dimension:string):Promise<import("./CostComparison").Comparison>;
          SyncUsage(day: string): Promise<import("./DeviceUsage").DeviceReport>;
          StartHandoff(test: string, review: string): Action;
          ParallelChecks(id: string, stop: boolean): Action;
          AcceptHandoff(id: string): Action;
          ClearHandoff(id: string): Action;
          ReportCheck(
            id: string,
            run: string,
            result: string,
            note: string,
          ): Action;
          TaskCard(id: string): Promise<string>;
          CloseTaskCard(id: string): Action;
          CheckRemoteModel(
            id: string,
          ): Promise<import("./remoteTask").PeerState>;
          NearbyShares(): Promise<string[]>;
          AdvertiseSharing(enabled:boolean): Action;
          VerifyNearby(raw:string,id:string): Action;
          Devices(): Promise<import("./Devices").DeviceView>;
          StartSharing(ip: string): Action;
          StartPersistentSharing(ip: string): Action;
          StopSharing(): Action;
          ReviewInvitation(id: string): Promise<string>;
          PairReview(raw: string): Action;
          PeerReview(id: string, start: boolean): Action;
          TaskInvitation(): Promise<string>;
          PairTasks(raw: string): Action;
          PeerTasks(id: string): Promise<import("./PeerTasks").Brief[]>;
          UsageInvitation(): Promise<string>;
          RevokeDevice(id: string): Action;
          PairModel(raw: string): Action;
          DemoInvitation(): Promise<string>;
          SendDemo(id: string): Action;
          LimitedInvitation(ids: string[], limit: number): Promise<string>;
          ModelInvitations(ids: string[]): Promise<string>;
          ModelInvitation(id: string): Promise<string>;
          PairUsage(raw: string): Action;
          RememberDevice(id: string, on: boolean): Action;
          NameDevice(id: string, name: string): Action;
          PauseDevice(id: string, paused: boolean): Action;
          ForgetDevice(id: string): Action;
          OfflineUsage(
            day: string,
            others: string[],
          ): Promise<import("./OfflineUsage").Report>;
          ExportAccounts(): Promise<string>;
          ImportAccounts(raw: string, apply: boolean): Promise<AccountBundle>;
          BackupCatalog(): Promise<BackupView>;
          CatalogBackups(): Promise<string[]>;
          RestoreCatalog(stamp: string, revision: string): Promise<BackupView>;
          InspectCatalog(): Promise<string>;
          OpenHealthOnLaunch(): Promise<boolean>;
          AppVersion(): Promise<string>;
          CheckUpdate(): Promise<UpdateResult>;
          OpenRelease(tag: string, format: string): Action;
          AgentAccess(): Promise<import("./agentAccess").Access>;
          SetAgentAmounts(amounts: boolean): Promise<import("./agentAccess").Access>;
          SetAgentAccess(enabled: boolean, amounts: boolean): Promise<import("./agentAccess").Access>;
          State(): Promise<State>;
          Variants(q:import('./Explore').Range,left:string,right:string):Promise<import('./Variants').VariantsReport>;
          Drivers(q:import('./Explore').Range,before:number,until:number):Promise<import('./Drivers').DriversReport>;
          ProjectOptions():Promise<Array<{Key:string;Label:string}>>;
          ProjectHealth(days:number):Promise<import("./projectHealth").HealthReport>;
          ProjectWeekly(offset:number):Promise<import("./projectWeekly").WeeklyReport>;
          ProjectWeeklyPreview():Promise<import("./weeklyNotice").WeeklyPreview>;
          ProjectDrivers(q:import("./projectHealth").Selection):Promise<import("./projectHealth").Drivers>;
          ProjectContext(q:import("./projectHealth").Selection):Promise<import("./projectHealth").ContextScope>;
          ProjectFollowups(id:string):Promise<import("./projectHealth").Followups>;
          Portfolio(q:import("./Explore").Range & {Project?:string}):Promise<import("./Portfolio").Portfolio>;
          Diagnose(q:import("./Explore").Range):Promise<import("./Incidents").Diagnosis>;
          BaselineMetrics(id:number,base:string,request:string): Promise<import("./EnvironmentMetrics").Metrics>;
          CompareBaseline(id:number,base:string,request:string): Promise<import("./EnvironmentDiff").Check>;
          Baselines(): Promise<import("./Baselines").Baseline[]>;
          SaveBaseline(id:number,name:string,request:string): Promise<number>;
          DeleteBaseline(id:number): Action;
          FollowUp(id:string):Promise<import("./FollowUp").FollowResult>;
          Sessions(q:import('./sessionCenter').SessionQuery):Promise<import('./sessionCenter').SessionList>;
          SessionProgress(id:string,snapshot:number):Promise<import('./progress').ProgressReport>;
          SessionGrowth(key:string,snapshot:number,index:number):Promise<import('./sessionGrowth').GrowthPage>;
          SessionCarryTrail(key:string,snapshot:number,id:string):Promise<import('./sessionGrowth').CarryTrail>;
          SessionReview(key:string,snapshot:number):Promise<import('./SessionReview').SessionReport>;
          CostCheck(key:string):Promise<import('./costCheck').CostCheck|null>;
          CostWatches():Promise<import('./costCheck').CostWatch[]|null>;
          StartContextCheck(key:string,target: import('./contextCoach').CoachTarget):Promise<import('./costCheck').CostCheck>;
          StartCostCheck(key:string):Promise<import('./costCheck').CostCheck>;
          ClearCostCheck(key:string,cutAt:number):Promise<void>;
          PickSessionProject():Promise<string>;
          LinkSession(key:string,snapshot:number,revision:string,id:string):Promise<void>;
          SessionCalls(key:string,snapshot:number,offset:number):Promise<Call[]>;
          RenameSession(key:string,name:string):Promise<void>;
          Activity(query:import('./activity').Query & { SessionGroup?: import('./SessionGroups').SessionMatch }):Promise<import('./activity').Activity>;
          RecentAlerts(snapshot:number): Promise<import("./alerts").AlertPage|null>;
          LiveRequests():Promise<import('./liveRequests').LiveSnapshot>;
          AnalysisPreview(source:import("./Brief").BriefSource,options:import("./Brief").BriefOptions):Promise<import("./Brief").BriefPreview>;
          DailySpend(asOf:number,snapshot:number):Promise<import('./daySpend').DaySpend>;
          HomeActivity(snapshot:number,day:number):Promise<import('./homeFacts').HomeReport|null>;
          Overview(snapshot:number,day:number):Promise<import('./activity').Overview|null>;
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
          StartCodexGateway(port: number): Action;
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
          CreateRun(
            name: string,
            client: string,
            model: string,
            limit: number,
            usd: number,
          ): Promise<string>;
          RunHistory(): Promise<import("./RunHistory").ClosedRun[]>;
          EndRun(id: string): Action;
          ExtendRun(id: string, expected: number, delta: number): Action;
          Task(name: string, limit: number, usd: number): Action;
          CodexAccount(): Promise<import("./subscription").Subscription>;
          CodexSnapshot(): Promise<Snapshot | null>;
          TencentUsage(key: string): Promise<{
            Quota: import("./CodeBuddyQuota").Quota;
            History: import("./CodeBuddyQuota").Point[] | null;
          }>;
          CodeBuddyQuota(
            key: string,
          ): Promise<import("./CodeBuddyQuota").Quota>;
          PrepareAnalysis(
            source: import("./Brief").BriefSource,
            options: import("./Brief").BriefOptions,
            entry: string,
          ): Promise<import("./ModelAnalysis").AnalysisPlan>;
          PrepareAnalysisWithLimit(
            source: import("./Brief").BriefSource,
            options: import("./Brief").BriefOptions,
            entry: string,
            limit: number,
          ): Promise<import("./ModelAnalysis").AnalysisPlan>;
          ConfirmAnalysis(id: string): Promise<import("./ModelAnalysis").AnalysisResult>;
          CancelAnalysis(id: string): Action;
          AnalysisTargets(): Promise<import("./ModelAnalysis").AnalysisTarget[]>;
          ProbeEntry(entry:string,kind:string): Promise<string>;
          Probe(id: number, model: string, kind: string): Promise<string>;
          UpdateReference(clear: boolean): Action;
          SetModelPrice(id: string, p: Price, clear: boolean): Action;
          UsagePage(
            from: number,
            until: number,
            snapshot: number,
            offset: number,
          ): Promise<import("./history").Page>;
          History(): Promise<Call[]>;
          RenameProject(id: string, name: string): Action;
          OpenProjectClient(client: string, revision: string): Action;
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
            ExtrasUnavailable?: boolean;
            Login: boolean;
            Builtin: boolean;
            Switched: boolean;
            Separate: boolean;
            InUse: boolean;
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
              Native: boolean;
              Builtin: boolean;
              Outcome: string;
              Provider: number; // 实际供应商 ID
              Requested: string; // 客户端原本请求的模型
              Upstream: string; // 实际发给上游的模型
              Status: number; // 最终 HTTP 状态
              At: number; // 完成时间，Unix 毫秒
            } | null; // 最近一次经该接入发出的请求
            Revision: string; // 配置摘要，写入前用来确认预览未过期
          }>;
          RebindCodex(
            model: string,
            revision: string,
            route: number,
            account: number,
          ): Action;
          SetCodexLogin(ids: string[], revision: string, builtin: boolean): Action;
          SetCodexProvider(ids: string[], revision: string): Action;
          SetCodexList(ids: string[], revision: string): Action;
          SetCodexApp(model: string, revision: string): Action;
          AccountModels(id: number, key: number): Promise<string[]>;
          StartAccount(id: number, key: number, port: number): Action;
          StartRoutes(port: number, strategy: string): Action;
          StartChat(id: number, model: string, port: number): Action;
          Start(id: number, model: string, port: number): Action;
          Stop(): Action;
          StopWithReport(): Action;
          AccessKey(): Promise<string>;
        };
      };
    };
  }
}
export const api = () => window.go.main.Desktop;
