import { Button } from "@/components/ui/button"
import {
    Dialog, DialogClose,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
    DialogTrigger,
} from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import {Loader, PlusIcon} from "lucide-react";
import {useTranslation} from "react-i18next";
import {z} from "zod";
import {FormProvider, useForm} from "react-hook-form";
import {zodResolver} from "@hookform/resolvers/zod";
import {FormControl, FormField, FormItem, FormLabel, FormMessage} from "@/components/ui/form";
import {Author, AuthorPostDto} from "@/src/models/Author";
import { http as axios } from "@/src/api/client";
import {apiURL} from "@/src/Keycloak";
import {useState} from "react";
import {useMutation, useQueryClient} from "@tanstack/react-query";


export function CreateAuthorDialog() {
    const {t} = useTranslation()
    const queryClient = useQueryClient()
    const [open, setOpen] = useState(false)

    const createAuthor = async(author: AuthorPostDto)=>{
        const response = await axios.post(apiURL+`/v1/authors`, author)
        return response.data
    }
    const {mutate, isPending, isError} = useMutation<Author, Error, AuthorPostDto>({
        mutationFn: createAuthor,
        onSuccess: async () => {
            setOpen(false)
            form.reset()
            await queryClient.invalidateQueries({queryKey: ["get", "/v1/authors"]})
        }
    })

    const formSchema = z.object({
        name: z
            .string()
            .min(1, { message: t("fieldRequired")! }),

        extraInformation: z.string(),
    });

    const form = useForm<z.infer<typeof formSchema>>({
        resolver: zodResolver(formSchema),
        defaultValues: {
            name: "",
            extraInformation: ""
        },
    })

    function onSubmit(values: z.infer<typeof formSchema>) {
        mutate(values)
    }

    return (

        <Dialog open={open} onOpenChange={setOpen}>
            <DialogTrigger render={<Button className="float-right ml-2" />}>
                <PlusIcon/> {t("sheets.add")}
            </DialogTrigger>
            <DialogContent className="sm:max-w-[425px]">
                <FormProvider {...form}>
                    <form onSubmit={form.handleSubmit(onSubmit)} className="space-y-8">
                <DialogHeader>
                    <DialogTitle>{t('add-authors')}</DialogTitle>
                    <DialogDescription>
                        {t('add-authors-description')}
                    </DialogDescription>
                </DialogHeader>
                        <FormField
                            control={form.control}
                            name="name"
                            render={({ field }) => (
                                <FormItem>
                                    <FormLabel>{t('name')}</FormLabel>
                                    <FormControl>
                                        <Input placeholder={t("authorPage.nameExample")} {...field} />
                                    </FormControl>
                                    <FormMessage />
                                </FormItem>
                            )}
                        />
                        <FormField
                            control={form.control}
                            name="extraInformation"
                            render={({ field }) => (
                                <FormItem>
                                    <FormLabel>{t('extraInformation')}</FormLabel>
                                    <FormControl>
                                        <Input placeholder={t("authorPage.extraExample")} {...field} />
                                    </FormControl>
                                    <FormMessage />
                                </FormItem>
                            )}
                        />
                {isError && <p role="alert" className="text-destructive text-sm">{t("authorPage.saveFailed")}</p>}
                <DialogFooter>
                    <DialogClose render={<Button type="button" variant="secondary" />}>{t('cancel')}</DialogClose>
                        <Button type="submit" >{
                            isPending? <Loader className="animate-spin"/>:
                            t('save')
                        }</Button>
                </DialogFooter>
            </form>
        </FormProvider>
            </DialogContent>
        </Dialog>

    )
}
