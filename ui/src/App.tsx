import './App.css'
import './index.css'
import "@fortawesome/fontawesome-free/css/all.min.css"
import {useKeycloak} from "./Keycloak/useKeycloak";
import {BrowserRouter, Navigate, Outlet, Route, Routes} from "react-router-dom";
import {OfflineBanner} from "./components/layout/OfflineBanner";
import {BottomNav, SideBar} from "./components/layout/SideBar";
import {useTranslation} from "react-i18next";
import React, {SuspenseProps} from 'react';
import {
    ScalesHelpViewLazyLoad,
    AuthorLazyLoad,
    ConcertViewLazyLoad,
    FolderViewLazyLoad, HelpViewLazyLoad, ImportExportViewLazyLoad, InstrumentHelpViewLazyLoad, InstrumentQuizViewLazyLoad, PartNotesViewLazyLoad,
    SearchElementViewLazyLoad
} from "./utils/LazyLoadComponents";
import WelcomePage from "./pages/WelcomePage";
import {NotesLayout} from "./components/notes/NotesLayout";
import {Loader2} from "lucide-react";
import {ProfileEdit} from "@/src/pages/ProfileEdit";
import {NoteDetailView} from "@/src/pages/NoteDetailView";
import {EventView} from "@/src/pages/EventView";
import {ClubView} from "@/src/pages/ClubView";
import {ClubDetailView} from "@/src/pages/ClubDetailView";
import {InviteAcceptView} from "@/src/pages/InviteAcceptView";
import {MyMessagesView} from "@/src/pages/MyMessagesView";
import {DashboardView} from "@/src/pages/DashboardView";
import {InventoryView} from "@/src/pages/InventoryView";
import {PlayerView} from "@/src/pages/PlayerView";
import {NotificationProvider} from "@/src/notifications/NotificationProvider";
import {AIChatLauncher} from "@/src/components/aichat/AIChatLauncher";
import {AppStatusToasts} from "@/src/components/AppStatusToasts";

function RootLayout() {
    return (
        <NotificationProvider>
            <div className="flex h-dvh flex-col overflow-hidden">
                <div className="flex min-h-0 flex-1">
                    <SideBar />
                    <div className="flex min-w-0 flex-1 flex-col">
                        <OfflineBanner />
                        <main className="min-h-0 flex-1 overflow-auto">
                            <Outlet />
                        </main>
                    </div>
                </div>
                <BottomNav />
            </div>
            <AIChatLauncher />
            <AppStatusToasts />
        </NotificationProvider>
    );
}

function App() {
    const {t} = useTranslation()
    const keycloak = useKeycloak()
    const isPublicInvitePath = window.location.pathname.includes("/ui/invite/")
    if(keycloak.tokenParsed === undefined && !isPublicInvitePath){
        return <Loader2/>
    }


    const Suspense = (children: SuspenseProps)=>{
        return <React.Suspense fallback={<div>{t('loading')}</div>}>
            {children.children}
             </React.Suspense>

    }

  return (
      <BrowserRouter basename="/ui">
          <Routes>
              <Route path="/invite/:token" element={<Suspense><InviteAcceptView/></Suspense>} />
              {/* Play mode is fullscreen, outside the app chrome. */}
              <Route path="/play/part/:clubId/:scoreId/:partId" element={<NotificationProvider><PlayerView/></NotificationProvider>} />
              <Route path="/play/:kind/:id/:eventId?" element={<NotificationProvider><PlayerView/></NotificationProvider>} />
              <Route element={<RootLayout />}>
                  <Route path="/" element={<Navigate to={"/dashboard"}/>}/>
                  <Route path={"/dashboard"} element={<DashboardView/>}/>
                  <Route path={"/welcome"} element={<WelcomePage/>}/>
                  <Route path="/profile/edit" element={<ProfileEdit/>}/>
                  <Route path="/myDates" element={<EventView/>}/>
                  <Route path="/help/scales" element={<Suspense><ScalesHelpViewLazyLoad/></Suspense>}/>
                  <Route path="/inventory" element={<InventoryView/>}/>
                  <Route path="/myMessages" element={<MyMessagesView/>}/>
                  <Route path="/help" element={<Suspense><HelpViewLazyLoad/></Suspense>}/>
                  <Route path="/help/instruments/:instrumentId" element={<Suspense><InstrumentHelpViewLazyLoad/></Suspense>}/>
                  <Route path="/help/instruments/:instrumentId/quiz" element={<Suspense><InstrumentQuizViewLazyLoad/></Suspense>}/>
                  <Route path="/createClub" element={<Suspense><ClubView/></Suspense>} />
                  <Route path="/clubs/:clubId" element={<Suspense><ClubDetailView/></Suspense>} />
                  <Route path="/clubs/:clubId/scores/:scoreId/parts/:partId" element={<Suspense><PartNotesViewLazyLoad/></Suspense>} />
                  <Route path="/noteManagement" element={<NotesLayout/>}>
                      <Route index element={<Navigate to="folders" replace/>}/>
                      <Route path={"/noteManagement/authors"} element={
                          <Suspense>
                              <AuthorLazyLoad/>
                          </Suspense>
                      }/>
                      <Route path={"/noteManagement/folders"} element={
                            <Suspense>
                                    <FolderViewLazyLoad/>
                            </Suspense>}
                      />
                      <Route path={"/noteManagement/notes"} element={
                          <Suspense>
                            <SearchElementViewLazyLoad/>
                          </Suspense>
                      }
                      />
                      <Route path={"/noteManagement/search"} element={
                          <Suspense>
                              <SearchElementViewLazyLoad/>
                          </Suspense>
                      }
                      />
                      <Route path={"/noteManagement/concerts"} element={
                          <Suspense>
                              <ConcertViewLazyLoad/>
                          </Suspense>
                      }/>
                      <Route path={"/noteManagement/io"} element={
                          <Suspense>
                              <ImportExportViewLazyLoad/>
                          </Suspense>
                      }/>
                  </Route>
                  <Route path={"/noteManagement/notes/:id"} element={
                        <Suspense>
                            <NoteDetailView/>
                        </Suspense>
                    }/>
              </Route>
          </Routes>
      </BrowserRouter>
  )
}

export default App
